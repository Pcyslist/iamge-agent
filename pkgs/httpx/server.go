package httpx

import (
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"

	"com.hihonor.imageagent/pkgs/log"
	"com.hihonor.imageagent/pkgs/util"
)

func traceMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		otel.GetTextMapPropagator().Inject(c.Request.Context(), propagation.HeaderCarrier(c.Writer.Header()))
		c.Next()
	}
}

func accessLogMiddleware(headersOnSuc [][]string, headersOnErr [][]string) gin.HandlerFunc {
	return func(c *gin.Context) {
		logHeaders := func(evt *zerolog.Event, headers [][]string) {
			for _, hs := range headers {
				for _, h := range hs {
					if v := c.GetHeader(h); v != "" {
						evt.Str(h, v)
						break
					}
				}
			}
		}

		startTime := time.Now()

		buf := util.NewLimitedBuffer(1024)
		c.Request.Body = io.NopCloser(io.TeeReader(c.Request.Body, buf))
		c.Next()

		evt := log.I(c.Request.Context())
		if c.Writer.Status() >= http.StatusBadRequest {
			if buf.Len() <= 0 && c.Request.Body != nil {
				_, _ = io.ReadAll(c.Request.Body)
			}
			evt = log.W(c.Request.Context()).Str("req", buf.String())
			logHeaders(evt, headersOnErr)
		} else {
			logHeaders(evt, headersOnSuc)
		}

		evt.Str("method", c.Request.Method).
			Str("path", c.Request.URL.Path).
			Int("status_code", c.Writer.Status()).
			Dur("latency", time.Since(startTime)).
			Err(c.Errors.Last())

		if c.Request.URL.RawQuery != "" {
			evt.Str("query", c.Request.URL.RawQuery)
		}

		evt.Msg("HttpServerLog")
	}
}

func NewServer(name string, headers [][]string, headersOnErr [][]string) *gin.Engine {
	r := gin.New()
	r.Use(
		gin.Recovery(),
		otelgin.Middleware(name, otelgin.WithSpanNameFormatter(spanNameFormatter)),
		traceMiddleware(),
		accessLogMiddleware(headers, headersOnErr),
	)
	return r
}

func spanNameFormatter(c *gin.Context) string {
	method := strings.ToUpper(c.Request.Method)
	if !slices.Contains([]string{
		http.MethodGet, http.MethodHead,
		http.MethodPost, http.MethodPut,
		http.MethodPatch, http.MethodDelete,
		http.MethodConnect, http.MethodOptions,
		http.MethodTrace,
	}, method) {
		method = "HTTP"
	}

	if c.Request.URL.Path != "" {
		return method + " " + c.Request.URL.Path
	}

	return method
}
