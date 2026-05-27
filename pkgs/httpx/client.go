package httpx

import (
	"io"
	"sync"
	"time"

	"github.com/imroc/req/v3"
	"github.com/rs/zerolog"

	"com.hihonor.imageagent/pkgs/log"
)

var (
	reqCliWithProxy    *req.Client
	reqCliWithoutPorxy *req.Client
)

func init() {
	reqCliWithProxy = req.C().WrapRoundTrip(wrapLogTransport())
	reqCliWithoutPorxy = req.C().SetProxy(nil).WrapRoundTrip(wrapLogTransport())
}

func GetClient() *req.Client {
	return reqCliWithProxy
}

func GetNoProxyClient() *req.Client {
	return reqCliWithoutPorxy
}

type logTransport struct {
	transport       req.RoundTripper
	defaultLogLevel zerolog.Level
	recordHeaders   []string
}

type logTransportOption func(*logTransport)

type logResponse struct {
	io.ReadCloser
	once      sync.Once
	startedAt time.Time
	evt       *zerolog.Event
}

func (b *logResponse) Close() error {
	b.once.Do(func() {
		b.evt.Dur("latency", time.Since(b.startedAt)).Msg("HttpClientLog")
	})
	return b.ReadCloser.Close()
}

func (p *logTransport) RoundTrip(r *req.Request) (*req.Response, error) {
	startedAt := time.Now()
	resp, err := p.transport.RoundTrip(r)

	evt := log.WithLevel(r.Context(), p.defaultLogLevel)
	if err != nil {
		evt = log.E(r.Context()).Err(err)
	}

	evt.Str("method", r.Method).
		Str("host", r.RawRequest.Host).
		Str("path", r.RawRequest.URL.Path).
		Dur("fb_latency", time.Since(startedAt))
	if resp != nil && resp.Response != nil {
		evt = evt.Int("status_code", resp.StatusCode)
		for _, header := range p.recordHeaders {
			evt.Str(header, resp.Header.Get(header))
		}

		if err == nil && resp.Body != nil {
			resp.Body = &logResponse{
				ReadCloser: resp.Body,
				startedAt:  startedAt,
				evt:        evt.Int("status_code", resp.StatusCode),
			}
		}
	}
	if resp == nil || resp.Response == nil || err != nil || resp.Body == nil {
		evt.Dur("latency", time.Since(startedAt)).Msg("HttpClientLog")
	}
	return resp, err
}

func wrapLogTransport(opts ...logTransportOption) req.RoundTripWrapper {
	return func(rt req.RoundTripper) req.RoundTripper {
		lt := &logTransport{
			transport:       rt,
			defaultLogLevel: zerolog.InfoLevel,
		}
		for _, o := range opts {
			o(lt)
		}
		return lt
	}
}
