// Copyright (c) Honor Device Co., Ltd. 2025-2025. All rights reserved.

package riskcontrol

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"github.com/IBM/sarama"
	"github.com/cenkalti/backoff/v5"
	"github.com/google/uuid"
	"github.com/imroc/req/v3"
	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/errgroup"

	"com.hihonor.imageagent/pkgs/kafka"
	"com.hihonor.imageagent/pkgs/log"
)

const (
	ResultUnsupport = "UNSUPPORT"
	ResultUnknown   = "UNKNOWN"
	ResultAccept    = "ACCEPT"
	ResultDubious   = "DUBIOUS"
	ResultValidate  = "VALIDATE"
	ResultReject    = "REJECT"

	IdentifyObjectTypeImage = "image"
	IdentifyObjectTypeVideo = "video"
	IdentifyObjectTypeText  = "text"
)

const (
	authFormat = "CLOUDSOA-HMAC-SHA256 appid=%s,timestamp=%d,signature=%s"
	signFormat = "POST&%s&&%s&appid=%s&timestamp=%d"

	imageIdentifyURL = "/scas/v1/imageIdentify"
	videoIdentifyURL = "/scas/v1/videoIdentify"
	textIdentifyURL  = "/scas/v1/textIdentify"

	defaultImageIdentifyTimeout   = time.Second * 10
	defaultVideoIdentifyTimeout   = time.Second * 20
	defaultIdentifyRequestTimeout = time.Second * 5
)

type IdentityObject struct {
	Type    string `json:"type"`
	Name    string `json:"name"`
	Content string `json:"content"`
	Result  string `json:"result"`
}

type Config struct {
	Host                   string        `yaml:"host" mapstructure:"host"`
	BusinessID             string        `yaml:"business_id" mapstructure:"business_id"`
	SecretKey              string        `yaml:"secret_key" mapstructure:"secret_key"`
	ImageSceneID           string        `yaml:"image_scene_id" mapstructure:"image_scene_id"`
	VideoSceneID           string        `yaml:"video_scene_id" mapstructure:"video_scene_id"`
	TextSceneID            string        `yaml:"text_scene_id" mapstructure:"text_scene_id"`
	ImageIdentifyTimeout   time.Duration `yaml:"image_identify_timeout" mapstructure:"image_identify_timeout"`
	VideoIdentifyTimeout   time.Duration `yaml:"video_identify_timeout" mapstructure:"video_identify_timeout"`
	IdentifyRequestTimeout time.Duration `yaml:"identify_request_timeout" mapstructure:"identify_request_timeout"`

	GroupID            string `yaml:"group_id" mapstructure:"group_id"`
	ImageIdentifyTopic string `yaml:"image_identify_topic" mapstructure:"image_identify_topic"`
	VideoIdentifyTopic string `yaml:"video_identify_topic" mapstructure:"video_identify_topic"`
}

type RiskControl struct {
	config   Config
	redisCli *redis.Client
	kafkaCli *kafka.Client
}

var (
	riskControl *RiskControl
)

func GetClient() *RiskControl {
	return riskControl
}

func New(cfg Config, redisCli *redis.Client, kafkaCli *kafka.Client) error {
	if cfg.Host == "" {
		return fmt.Errorf("host is required")
	}
	if cfg.BusinessID == "" {
		return fmt.Errorf("business_id is required")
	}
	if cfg.SecretKey == "" {
		return fmt.Errorf("secret_key is required")
	}
	if cfg.ImageSceneID == "" && cfg.VideoSceneID == "" && cfg.TextSceneID == "" {
		return fmt.Errorf("at least on of image_scene_id, video_scene_id or text_scene_id is required")
	}
	if cfg.ImageSceneID != "" || cfg.VideoSceneID != "" {
		if len(cfg.GroupID) == 0 {
			return fmt.Errorf("group_id is required")
		}
		if cfg.ImageSceneID != "" {
			if cfg.ImageIdentifyTopic == "" {
				return fmt.Errorf("image_identify_topic is required")
			}
		}
		if cfg.VideoSceneID != "" {
			if cfg.VideoIdentifyTopic == "" {
				return fmt.Errorf("video_identify_topic is required")
			}
		}
	}
	if cfg.ImageIdentifyTimeout == 0 {
		cfg.ImageIdentifyTimeout = defaultImageIdentifyTimeout
	}
	if cfg.VideoIdentifyTimeout == 0 {
		cfg.VideoIdentifyTimeout = defaultVideoIdentifyTimeout
	}
	if cfg.IdentifyRequestTimeout == 0 {
		cfg.IdentifyRequestTimeout = defaultIdentifyRequestTimeout
	}

	rc := &RiskControl{
		config:   cfg,
		redisCli: redisCli,
		kafkaCli: kafkaCli,
	}
	if err := rc.StartConsumeImageIdentity(context.Background()); err != nil {
		return err
	}
	if err := rc.StartConsumeVideoIdentity(context.Background()); err != nil {
		return err
	}
	riskControl = rc

	log.D(context.Background()).
		Str("host", cfg.Host).
		Str("business_id", cfg.BusinessID).
		Str("image_scene_id", cfg.ImageSceneID).
		Str("video_scene_id", cfg.VideoSceneID).
		Str("text_scene_id", cfg.TextSceneID).
		Dur("image_identify_timeout", cfg.ImageIdentifyTimeout).
		Dur("video_identify_timeout", cfg.VideoIdentifyTimeout).
		Dur("identify_request_timeout", cfg.IdentifyRequestTimeout).
		Str("group_id", cfg.GroupID).
		Str("image_identify_topic", cfg.ImageIdentifyTopic).
		Str("video_identify_topic", cfg.VideoIdentifyTopic).
		Msg("RiskControlConfig")
	return nil
}

func (r *RiskControl) IdentityText(ctx context.Context, text string) string {
	idObj := &IdentityObject{
		Type:    IdentifyObjectTypeText,
		Content: text,
		Result:  ResultUnknown,
	}
	_, _ = r.Identity(ctx, []*IdentityObject{idObj})
	return idObj.Result
}

func (r *RiskControl) Identity(ctx context.Context, objs []*IdentityObject) ([]*IdentityObject, error) {
	eg, ctx := errgroup.WithContext(ctx)
	eg.SetLimit(len(objs))
	for _, obj := range objs {
		eg.Go(func(obj *IdentityObject) func() error {
			// 以下情况都按成功处理（只有明确获取到审核结果不为"ACCEPT"才认为失败）
			// * 请求 Identity 接口失败
			// * 超时未获取到 Identity 的结果
			// * Identity 结果内容格式不合法

			return func() error {
				var err error
				taskID := uuid.NewString()
				startTime := time.Now()

				defer func() {
					log.I(ctx).Err(err).
						Str("task_id", taskID).
						Str("type", obj.Type).
						Str("name", obj.Name).
						Str("content", obj.Content).
						Dur("latency", time.Since(startTime)).
						Str("result", obj.Result).
						Msg("IdentityResult")
				}()

				switch obj.Type {
				case "image":
					obj.Result, err = r.imageIdentify(ctx, taskID, obj.Content)
				case "video":
					obj.Result, err = r.videoIdentify(ctx, taskID, obj.Content)
				case "text":
					obj.Result, err = r.textIdentify(ctx, taskID, obj.Content)
				default:
					obj.Result = ResultUnsupport
				}
				if err != nil {
					obj.Result = ResultUnknown
				}
				return nil
			}
		}(obj))
	}
	if err := eg.Wait(); err != nil {
		return nil, err
	}
	return objs, nil
}

func (r *RiskControl) imageIdentify(ctx context.Context, taskID, url string) (string, error) {
	idReq := imageIdentifyReq{
		TaskID:     taskID,
		UID:        "1",
		BusinessID: r.config.BusinessID,
		SceneID:    r.config.ImageSceneID,
		ReqTime:    time.Now().Format(time.RFC3339),
		ImageURLs:  []imageIdentifyObj{{Name: uuid.NewString(), URL: url}},
	}
	idResp := &imageIdentifyResp{}

	idReqData, err := json.Marshal(idReq)
	if err != nil {
		return "", fmt.Errorf("marshal image identify request: %w", err)
	}

	authToken, err := r.genAuthToken(imageIdentifyURL, string(idReqData))
	if err != nil {
		return "", fmt.Errorf("image identity: %w", err)
	}

	if _, err = req.C().
		SetProxy(nil).
		SetTimeout(r.config.IdentifyRequestTimeout).
		R().SetContext(ctx).
		SetBodyJsonMarshal(idReq).
		SetErrorResult(idResp).
		SetSuccessResult(idResp).
		SetHeader("Authorization", authToken).
		SetHeader("Content-Type", "application/json").
		Post(r.config.Host + imageIdentifyURL); err != nil {
		return "", fmt.Errorf("do image identity: %w", err)
	}
	if idResp.ResultCode != 0 {
		return "", fmt.Errorf("do image identity: %s", idResp.ResultMessage)
	}

	idResult, err := r.waitForImageIdentifyResult(ctx, taskID)
	if err != nil {
		return "", err
	}
	return idResult.Result[0].SecurityResult, nil
}

func (r *RiskControl) videoIdentify(ctx context.Context, taskID, url string) (string, error) {
	idReq := videoIdentifyReq{
		TaskID:     taskID,
		UID:        "1",
		BusinessID: r.config.BusinessID,
		SceneID:    r.config.VideoSceneID,
		ReqTime:    time.Now().Format(time.RFC3339),
		Message:    []videoIdentifyObj{{VideoID: uuid.NewString(), URL: url}},
	}
	idResp := &videoIdentifyResp{}

	idReqData, err := json.Marshal(idReq)
	if err != nil {
		return "", fmt.Errorf("marshal video identity request, %w", err)
	}

	authToken, err := r.genAuthToken(videoIdentifyURL, string(idReqData))
	if err != nil {
		return "", fmt.Errorf("video identity: %w", err)
	}

	if _, err = req.C().
		SetProxy(nil).
		SetTimeout(r.config.IdentifyRequestTimeout).
		R().SetContext(ctx).
		SetBodyBytes(idReqData).
		SetErrorResult(idResp).
		SetSuccessResult(idResp).
		SetHeader("Authorization", authToken).
		SetHeader("Content-Type", "application/json").
		Post(r.config.Host + videoIdentifyURL); err != nil {
		return "", fmt.Errorf("do video identity: %w", err)
	}
	if idResp.ResultCode != 0 {
		return "", fmt.Errorf("do video identity: %s", idResp.ResultMessage)
	}

	idResult, err := r.waitForVideoIdentifyResult(ctx, taskID)
	if err != nil {
		return "", fmt.Errorf("video identify result: %w", err)
	}
	if idResult.ResultCode != 0 {
		return "", fmt.Errorf("video identify result: %s", idResult.ResultMessage)
	}
	return idResult.Result.SecurityResult, nil
}

func (r *RiskControl) textIdentify(ctx context.Context, taskID, text string) (string, error) {
	idReq := textIdentifyReq{
		TaskID:     taskID,
		UID:        "1",
		BusinessID: r.config.BusinessID,
		SceneID:    r.config.TextSceneID,
		ReqTime:    time.Now().Format(time.RFC3339),
		Message:    textIdentifyObj{Text: text},
	}
	idResp := &textIdentifyResp{}

	idReqData, err := json.Marshal(idReq)
	if err != nil {
		return "", fmt.Errorf("marshal text identify request: %w", err)
	}

	authToken, err := r.genAuthToken(textIdentifyURL, string(idReqData))
	if err != nil {
		return "", fmt.Errorf("text identity: %w", err)
	}

	if _, err = req.C().
		SetProxy(nil).
		SetTimeout(r.config.IdentifyRequestTimeout).
		R().SetContext(ctx).
		SetBodyJsonMarshal(idReq).
		SetErrorResult(idResp).
		SetSuccessResult(idResp).
		SetHeader("Authorization", authToken).
		SetHeader("Content-Type", "application/json").
		Post(r.config.Host + textIdentifyURL); err != nil {
		return "", fmt.Errorf("do text identity: %w", err)
	}
	if idResp.ResultCode != 0 {
		return "", fmt.Errorf("do text identity: %s", idResp.ResultMessage)
	}
	return idResp.SecurityResult, nil
}

func (r *RiskControl) waitForImageIdentifyResult(ctx context.Context, taskID string) (*imageIdentifyAsyncResp, error) {
	key := fmt.Sprintf("datamesh:imageidentify:%s", taskID)
	cmd := r.redisCli.BLPop(ctx, r.config.ImageIdentifyTimeout, key)
	if cmd.Err() != nil {
		return nil, fmt.Errorf("blpop from redis: %s, %w", key, cmd.Err())
	} else if len(cmd.Val()) != 2 {
		return nil, fmt.Errorf("blpop returns with invalid values")
	}

	asyncResp := &imageIdentifyAsyncResp{}
	if err := json.Unmarshal([]byte(cmd.Val()[1]), asyncResp); err != nil {
		return nil, fmt.Errorf("unmarshal image identity response: %v", err)
	}

	return asyncResp, nil
}

func (r *RiskControl) waitForVideoIdentifyResult(ctx context.Context, taskID string) (*videoIdentifyAsyncResp, error) {
	key := fmt.Sprintf("datamesh:videoidentify:%s", taskID)
	cmd := r.redisCli.BLPop(ctx, r.config.VideoIdentifyTimeout, key)
	if cmd.Err() != nil {
		return nil, fmt.Errorf("blpop from redis: %s, %w", key, cmd.Err())
	} else if len(cmd.Val()) != 2 {
		return nil, fmt.Errorf("blpop returns with invalid values")
	}

	asyncResp := &videoIdentifyAsyncResp{}
	if err := json.Unmarshal([]byte(cmd.Val()[1]), asyncResp); err != nil {
		return nil, fmt.Errorf("unmarshal video identity response: %v", err)
	}

	return asyncResp, nil
}

func (r *RiskControl) genAuthToken(identifyURL, body string) (string, error) {
	timeMillis := time.Now().UnixNano() / int64(time.Millisecond)
	v := fmt.Sprintf(signFormat, identifyURL, body, r.config.BusinessID, timeMillis)

	mac := hmac.New(sha256.New, []byte(r.config.SecretKey))
	if _, err := mac.Write([]byte(v)); err != nil {
		return "", fmt.Errorf("sign identify auth: %w", err)
	}
	sign := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	return fmt.Sprintf(authFormat, r.config.BusinessID, timeMillis, sign), nil
}

func (r *RiskControl) onImageIdentityMessage(ctx context.Context, msg *sarama.ConsumerMessage) error {
	key := fmt.Sprintf("datamesh:imageidentify:%s", msg.Key)

	pipe := r.redisCli.Pipeline()
	_ = pipe.RPush(ctx, key, msg.Value)
	_ = pipe.Expire(ctx, key, r.config.ImageIdentifyTimeout*2)
	if _, err := pipe.Exec(ctx); err != nil {
		return backoff.Permanent(fmt.Errorf("push message to redis: %s, %w", key, err))
	}
	return nil
}

func (r *RiskControl) onVideoIdentifyMessage(ctx context.Context, msg *sarama.ConsumerMessage) error {
	key := fmt.Sprintf("datamesh:videoidentify:%s", msg.Key)

	pipe := r.redisCli.Pipeline()
	_ = pipe.RPush(ctx, key, msg.Value)
	_ = pipe.Expire(ctx, key, r.config.VideoIdentifyTimeout*2)
	if _, err := pipe.Exec(ctx); err != nil {
		return backoff.Permanent(fmt.Errorf("push message to redis: %s, %w", key, err))
	}
	return nil
}

func (r *RiskControl) StartConsumeImageIdentity(ctx context.Context) error {
	if r.config.ImageIdentifyTopic == "" || r.config.ImageSceneID == "" {
		return nil
	}

	return r.kafkaCli.RegisterConsumer(ctx, r.config.GroupID, r.config.ImageIdentifyTopic, r.onImageIdentityMessage)
}

func (r *RiskControl) StartConsumeVideoIdentity(ctx context.Context) error {
	if r.config.VideoIdentifyTopic == "" || r.config.VideoSceneID == "" {
		return nil
	}

	return r.kafkaCli.RegisterConsumer(ctx, r.config.GroupID, r.config.VideoIdentifyTopic, r.onVideoIdentifyMessage)
}

// image identify struct definitions
type imageIdentifyObj struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type imageIdentifyReq struct {
	TaskID     string             `json:"taskID"`
	UID        string             `json:"uid"`
	BusinessID string             `json:"businessID"`
	SceneID    string             `json:"sceneID"`
	ReqTime    string             `json:"reqTime"`
	ImageURLs  []imageIdentifyObj `json:"imageURLs"`
}
type imageIdentifyResp struct {
	TaskID        string `json:"taskID"`
	ResultCode    int    `json:"resultCode"`
	ResultMessage string `json:"resultMessage"`
}

type imageIdentifyResult struct {
	AdditionCode     int      `json:"additionCode"`
	Channel          string   `json:"channel"`
	CurNum           int      `json:"curNum"`
	ImageURL         string   `json:"imageURL"`
	ManualPolicyType int      `json:"manualPolicyType"`
	MatchedWhite     bool     `json:"matchedWhite"`
	Name             string   `json:"name"`
	RiskLabels       []string `json:"riskLabels"`
	SecurityResult   string   `json:"securityResult"`
	SeqNo            string   `json:"seqNo"`
	Status           int      `json:"status"`
	SubRiskLabels    []string `json:"subRiskLabels"`
}

type imageIdentifyAsyncResp struct {
	DmqMsgKey     string                `json:"dmqMsgKey"`
	DmqRequestID  string                `json:"dmqRequestId"`
	IsHonorModel  bool                  `json:"isHonorModel"`
	Level         int                   `json:"level"`
	Result        []imageIdentifyResult `json:"result"`
	ResultCode    int                   `json:"resultCode"`
	ResultMessage string                `json:"resultMessage"`
	TaskID        string                `json:"taskId"`
	Topic         string                `json:"topic"`
}

// video identify struct definitions
type videoIdentifyObj struct {
	VideoID string `json:"videoId"`
	URL     string `json:"url"`
}

type videoIdentifyReq struct {
	TaskID     string             `json:"taskID"`
	UID        string             `json:"uid"`
	BusinessID string             `json:"businessID"`
	SceneID    string             `json:"sceneID"`
	ReqTime    string             `json:"reqTime"`
	Message    []videoIdentifyObj `json:"message"`
}

type videoIdentifyResp imageIdentifyResp

type videoIdentifyResult struct {
	Channel        string `json:"channel"`
	SecurityResult string `json:"securityResult"`
	Status         int    `json:"status"`
	VideoID        string `json:"videoId"`
	VideoURL       string `json:"videoUrl"`
}

type videoIdentifyAsyncResp struct {
	DMQMsgKey     string               `json:"dmqMsgKey"`
	DMQRequestID  string               `json:"dmqRequestId"`
	ResultCode    int                  `json:"resultCode"`
	ResultMessage string               `json:"resultMessage"`
	TaskID        string               `json:"taskID"`
	Topic         string               `json:"topic"`
	Result        *videoIdentifyResult `json:"result"`
}

// text identify struct definitions
type textIdentifyObj struct {
	Text string `json:"text"`
}

type textIdentifyReq struct {
	TaskID     string          `json:"taskID"`
	UID        string          `json:"uid"`
	BusinessID string          `json:"businessID"`
	SceneID    string          `json:"sceneID"`
	ReqTime    string          `json:"reqTime"`
	Message    textIdentifyObj `json:"message"`
}

type textIdentifyResp struct {
	TaskID         string   `json:"taskID"`
	ResultCode     int      `json:"resultCode"`
	ResultMessage  string   `json:"resultMessage"`
	SecurityResult string   `json:"securityResult"`
	RiskLabels     []string `json:"riskLabels"`
}
