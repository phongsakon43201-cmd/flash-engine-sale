package config

import (
	"fmt"
	"strings"

	"github.com/redis/go-redis/v9"
)

func (c *Config) RedisOptions() (*redis.Options, error) {
	if strings.TrimSpace(c.RedisURL) != "" {
		options, err := redis.ParseURL(c.RedisURL)
		if err != nil {
			return nil, fmt.Errorf("parse REDIS_URL: %w", err)
		}
		return options, nil
	}

	return &redis.Options{
		Addr:     c.RedisAddr,
		Password: c.RedisPassword,
		DB:       0,
	}, nil
}
