package kafka

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/IBM/sarama"
	"github.com/cenkalti/backoff/v5"
	"github.com/dnwe/otelsarama"
	"go.opentelemetry.io/otel"

	"com.hihonor.imageagent/pkgs/log"
)

type Config struct {
	Brokers       []string `yaml:"brokers" mapstructure:"brokers"`
	User          string   `yaml:"user" mapstructure:"user"`
	Password      string   `yaml:"password" mapstructure:"password"`
	CertLocations []string `yaml:"cert_locations" mapstructure:"cert_locations"`
}

type Client struct {
	config       *Config
	saramaConfig *sarama.Config

	consumers []*consumer
}

func NewClient(config *Config) (*Client, error) {
	if len(config.Brokers) == 0 {
		return nil, fmt.Errorf("brokers is required")
	}
	if len(config.User) == 0 {
		return nil, fmt.Errorf("user is required")
	}
	if len(config.Password) == 0 {
		return nil, fmt.Errorf("password is required")
	}

	var err error
	sconfig := sarama.NewConfig()
	sconfig.Consumer.Group.Rebalance.Strategy = sarama.NewBalanceStrategyRoundRobin()
	sconfig.Consumer.Offsets.Initial = sarama.OffsetOldest

	sconfig.Net.SASL.Enable = true
	sconfig.Net.SASL.User = config.User
	sconfig.Net.SASL.Password = config.Password
	sconfig.Net.SASL.Mechanism = sarama.SASLTypePlaintext

	sconfig.Net.TLS.Enable = true
	sconfig.Net.TLS.Config, err = createTLSConfig(config.CertLocations)
	if err != nil {
		return nil, fmt.Errorf("failed to create TLS configuration: %w", err)
	}

	log.D(context.Background()).Strs("brokers", config.Brokers).Str("user", config.User).Msg("KafkaConfig")
	return &Client{config: config, saramaConfig: sconfig}, nil
}

type ConsumeFunc func(context.Context, *sarama.ConsumerMessage) error

type consumer struct {
	topics        []string
	client        sarama.Client
	consumerGroup sarama.ConsumerGroup
	consumeFunc   ConsumeFunc

	gb    backoff.BackOff
	mb    backoff.BackOff
	ready chan struct{}
	wg    sync.WaitGroup
}

func (c *Client) RegisterConsumer(ctx context.Context, groupID string, topic string, cf ConsumeFunc) error {
	client, err := sarama.NewClient(c.config.Brokers, c.saramaConfig)
	if err != nil {
		return fmt.Errorf("new kafka client: %w", err)
	}

	consumerGroup, err := sarama.NewConsumerGroupFromClient(groupID, client)
	if err != nil {
		return fmt.Errorf("new consumer group: %w", err)
	}

	gb := backoff.NewExponentialBackOff()
	gb.RandomizationFactor = 0
	gb.InitialInterval = 100 * time.Millisecond
	gb.Multiplier = 2
	gb.MaxInterval = 30 * time.Second

	mb := backoff.NewExponentialBackOff()
	mb.RandomizationFactor = 0
	mb.MaxInterval = 30 * time.Second

	consumer := &consumer{
		topics:        []string{topic},
		client:        client,
		consumerGroup: consumerGroup,
		consumeFunc:   cf,

		gb:    gb,
		mb:    mb,
		ready: make(chan struct{}),
	}
	if err = consumer.Start(ctx); err != nil {
		return fmt.Errorf("start consumer: %s, %w", topic, err)
	}

	c.consumers = append(c.consumers, consumer)
	return nil
}

func (c *consumer) Start(ctx context.Context) error {
	handler := otelsarama.WrapConsumerGroupHandler(
		sarama.ConsumerGroupHandler(c),
	)

	c.wg.Add(1)
	go func() {
		defer c.wg.Done()

		operation := func() (string, error) {
			err := c.consumerGroup.Consume(ctx, c.topics, handler)
			// 主动调用了ConsumerGroup.Close()，消费组关闭，退出消费逻辑
			if errors.Is(err, sarama.ErrClosedConsumerGroup) {
				return "", nil
			}

			// 消费组运行其他异常的错误处理（例如与kafka broker断开连接），则尝试重新启动消费
			if err != nil {
				log.E(ctx).Err(err).Msgf("kafka consumer group stops unexpectedly: topis[%s]", strings.Join(c.topics, ","))
				return "", err
			}

			// 消费组rebalance后的处理逻辑，返回error尝试重新启动消费
			c.ready = make(chan struct{})
			c.gb.Reset()
			return "rebalance", fmt.Errorf("rebalance")
		}

		opts := []backoff.RetryOption{
			backoff.WithBackOff(c.gb),
			backoff.WithMaxElapsedTime(0),
		}
		if _, err := backoff.Retry(ctx, operation, opts...); err != nil {
			log.E(ctx).Err(err).Msgf("kafka consumer group quits unexpectedly: topis[%s]", strings.Join(c.topics, ","))
			return
		}

		log.I(ctx).Msgf("kafka consumer group is closed or stops: topis[%s]", strings.Join(c.topics, ","))
	}()

	<-c.ready
	return nil
}

func (c *consumer) Close(_ context.Context) error {
	_ = c.consumerGroup.Close()
	c.wg.Wait()
	return nil
}

func (c *consumer) Setup(sarama.ConsumerGroupSession) error {
	close(c.ready)
	log.I(context.Background()).Msgf("kafka consumer group (re)started")
	return nil
}

func (c *consumer) Cleanup(sarama.ConsumerGroupSession) error {
	return nil
}

func (c *consumer) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	c.mb.Reset()
	for {
		select {
		case <-session.Context().Done():
			log.I(session.Context()).Msg("session was closed")
			return nil
		case msg, ok := <-claim.Messages():
			if !ok {
				log.I(session.Context()).Msg("message channel was closed")
				return nil
			}

			ctx := extractFromConsumerMessage(session.Context(), msg)
			operation := func() (string, error) {
				var err error
				startAt := time.Now()
				evt := log.I(ctx)

				defer func() {
					if err != nil {
						evt = log.E(ctx).Err(err).Str("message", string(msg.Value))
					}

					evt.Dur("latency", time.Since(startAt)).
						Str("topic", msg.Topic).
						Int32("partition", msg.Partition).
						Int64("offset", msg.Offset).
						Msgf("ConsumeLog")
				}()

				defer func() {
					if e := recover(); e != nil {
						err = fmt.Errorf("panic: %v", e)
					}
				}()

				// consumeFunc返回值的处理逻辑：
				// * 若返回nil，则代表处理成功，退出重试循环，标注消费完成。
				// * 若返回backoff.PermanentError，则代表消费失败，不再重试，退出重试循环，标注消费完成。
				// * 若返回其他error，则代表消费失败，并进入重试逻辑。
				if err = c.consumeFunc(ctx, msg); err != nil {
					var permanent *backoff.PermanentError
					if errors.As(err, &permanent) {
						return "permanent", err
					}
					return "", err
				}
				return "", nil
			}

			// 重试过程中，检测到当前session已结束，则立即退出
			opts := []backoff.RetryOption{
				backoff.WithBackOff(c.mb),
				backoff.WithMaxElapsedTime(0),
			}
			flag, err := backoff.Retry(session.Context(), operation, opts...)
			if err != nil && flag != "permanent" {
				return err
			}
			session.MarkMessage(msg, "")
		}
	}
}

// Written by AI, Should be updated if not meet the requirements
func createTLSConfig(locatins []string) (*tls.Config, error) {
	certFiles := []string{}
	for _, location := range locatins {
		if fi, err := os.Stat(location); err != nil {
			return nil, fmt.Errorf("location %s unavailable", location)
		} else if !fi.IsDir() {
			certFiles = append(certFiles, location)
		} else {
			if err = filepath.WalkDir(location, func(path string, d fs.DirEntry, err error) error {
				if err != nil {
					return fmt.Errorf("failed to wark dir %s: %w", path, err)
				}
				if !d.IsDir() {
					ext := strings.ToLower(filepath.Ext(path))
					if ext == ".pem" || ext == ".crt" || ext == ".cer" {
						certFiles = append(certFiles, path)
					}
				}
				return nil
			}); err != nil {
				return nil, err
			}
		}
	}

	if len(certFiles) == 0 {
		return &tls.Config{InsecureSkipVerify: true}, nil
	}

	certPool := x509.NewCertPool()
	for _, location := range locatins {
		pemData, err := os.ReadFile(location)
		if err != nil {
			return nil, fmt.Errorf("failed to read %q: %w", location, err)
		}
		if !certPool.AppendCertsFromPEM(pemData) {
			return nil, fmt.Errorf("failed to parse any PEM certificate from %q", location)
		}
	}

	return &tls.Config{
		RootCAs:            certPool,
		InsecureSkipVerify: false,
	}, nil
}

// func injectToProducerMessage(ctx context.Context, msg *sarama.ProducerMessage) {
// 	otel.GetTextMapPropagator().Inject(ctx, otelsarama.NewProducerMessageCarrier(msg))
// }

// func extractFromProducerMessage(ctx context.Context, msg *sarama.ProducerMessage) context.Context {
// 	return otel.GetTextMapPropagator().Extract(ctx, otelsarama.NewProducerMessageCarrier(msg))
// }

func extractFromConsumerMessage(ctx context.Context, msg *sarama.ConsumerMessage) context.Context {
	return otel.GetTextMapPropagator().Extract(ctx, otelsarama.NewConsumerMessageCarrier(msg))
}
