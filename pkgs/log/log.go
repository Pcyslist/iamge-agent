// Copyright (c) Honor Device Co., Ltd. 2025-2025. All rights reserved.

package log

import (
	"context"
	"os"

	"github.com/rs/zerolog"

	"com.hihonor.imageagent/pkgs/trace"
)

var defaultLogger zerolog.Logger

func init() {
	defaultLogger = zerolog.New(os.Stdout).With().Logger()
}

func D(ctx context.Context) *zerolog.Event {
	return with(ctx, defaultLogger.Debug())
}

func I(ctx context.Context) *zerolog.Event {
	return with(ctx, defaultLogger.Info())
}

func W(ctx context.Context) *zerolog.Event {
	return with(ctx, defaultLogger.Warn())
}

func E(ctx context.Context) *zerolog.Event {
	return with(ctx, defaultLogger.Error())
}

func F(ctx context.Context) *zerolog.Event {
	return with(ctx, defaultLogger.Fatal())
}

func WithLevel(ctx context.Context, lvl zerolog.Level) *zerolog.Event {
	return with(ctx, defaultLogger.WithLevel(lvl))
}

func SetLogLevel(logLevel zerolog.Level) {
	zerolog.SetGlobalLevel(logLevel)
}

func with(ctx context.Context, evt *zerolog.Event) *zerolog.Event {
	traceID := trace.GetTraceID(ctx)
	if traceID == "" {
		traceID = "dead"
	}

	return evt.Timestamp().Str("trace_id", traceID)
}
