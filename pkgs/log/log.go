// Copyright (c) Honor Device Co., Ltd. 2025-2025. All rights reserved.

package log

import (
	"context"
	"io"
	"log"
	"os"

	"github.com/rs/zerolog"
	"gopkg.in/natefinch/lumberjack.v2"

	"com.hihonor.imageagent/pkgs/trace"
)

type Config struct {
	App        string `mapstructure:"app"`
	Level      string `mapstructure:"level"`
	FileName   string `mapstructure:"filename"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxAge     int    `mapstructure:"max_age"`
	MaxBackups int    `mapstructure:"max_backups"`
}

var (
	defaultLogger            zerolog.Logger
	defaultLogFileMaxMBSize  = 100
	defaultLogFileMaxBackups = 100
	defaultLogFileMaxAge     = 30
)

func Init(cfg Config) {
	lvl, _ := zerolog.ParseLevel(cfg.Level)
	if lvl == zerolog.NoLevel {
		lvl = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(lvl)
	zerolog.TimeFieldFormat = "2006-01-02T15:04:05.999Z07:00"

	writers := []io.Writer{os.Stdout}

	if cfg.FileName != "" {
		if cfg.MaxSize <= 0 {
			cfg.MaxSize = defaultLogFileMaxMBSize
		}
		if cfg.MaxBackups <= 0 {
			cfg.MaxBackups = defaultLogFileMaxBackups
		}
		if cfg.MaxAge <= 0 {
			cfg.MaxAge = defaultLogFileMaxAge
		}
		writers = append(writers, &lumberjack.Logger{
			Filename:   cfg.FileName,
			MaxSize:    cfg.MaxSize,
			MaxBackups: cfg.MaxBackups,
			MaxAge:     cfg.MaxAge,
			Compress:   false,
		})
	}

	l := zerolog.New(io.MultiWriter(writers...)).With()
	if cfg.App != "" {
		l = l.Str("app", cfg.App)
	}
	defaultLogger = l.Logger()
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

func Fatalf(format string, v ...any) {
	log.Fatalf(format, v...)
}
