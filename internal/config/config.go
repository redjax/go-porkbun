package config

import (
	"fmt"
	"os"
	"time"
)

type Config struct {
	WatchInterval time.Duration
}

func Load() (*Config, error) {
	interval := os.Getenv("WATCH_INTERVAL")

	if interval == "" {
		interval = "5m"
	}

	duration, err := time.ParseDuration(interval)
	if err != nil {
		return nil, fmt.Errorf(
			"invalid WATCH_INTERVAL: %w",
			err,
		)
	}

	return &Config{
		WatchInterval: duration,
	}, nil
}
