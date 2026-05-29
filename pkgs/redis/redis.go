// Copyright (c) Honor Device Co., Ltd. 2025-2025. All rights reserved.

package redis

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/redis/go-redis/v9"
)

type Config struct {
	Addr         string `mapstructure:"addr"`
	Password     string `mapstructure:"password"`
	DB           int    `mapstructure:"db"`
	PoolSize     int    `mapstructure:"pool_size"`
	MinIdelConns int    `mapstructure:"min_idle_conns"`
}

func NewClient(ctx context.Context, config *Config) (*redis.Client, error) {
	if config.Addr == "" {
		return nil, fmt.Errorf("brokers is required")
	}

	cli := redis.NewClient(&redis.Options{
		Addr:                  config.Addr,
		Password:              config.Password,
		DisableIdentity:       true,
		PoolSize:              config.PoolSize,
		MinIdleConns:          config.MinIdelConns,
		ContextTimeoutEnabled: true,
	})

	if err := cli.Ping(ctx).Err(); err != nil {
		return nil, err
	}
	if err := redisotel.InstrumentTracing(cli); err != nil {
		return nil, err
	}
	if err := redisotel.InstrumentMetrics(cli); err != nil {
		return nil, err
	}

	return cli, nil
}
