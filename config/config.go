// Package config defines the config
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL       string
	Port              int
	MaxGap            time.Duration
	HeartbeatInterval time.Duration
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	dbURL := os.Getenv("DATABASE_URL")
	fmt.Printf("database url: %s\n", dbURL)
	if dbURL == "" {
		return nil, fmt.Errorf(
			"DATABASE_URL is required\n\n" +
				" export DATABASE_URL=\"postgres://user:pass@localhost5432/codepulse?sslmode=disable\"",
		)
	}

	port := 7890
	if p := os.Getenv("PORT"); p != "" {
		if v, err := strconv.Atoi(p); err == nil && v > 0 {
			port = v
		}
	}

	maxGap := 2 * time.Minute
	if g := os.Getenv("MAX_GAP_SECONDS"); g != "" {
		if v, err := strconv.Atoi(g); err == nil && v > 0 {
			maxGap = time.Duration(v) * time.Second
		}
	}

	interval := 10 * time.Second
	if i := os.Getenv("HEARTBEAT_INTERVAL_SECONDS"); i != "" {
		if v, err := strconv.Atoi(i); err == nil && v > 0 {
			interval = time.Duration(v) * time.Second
		}
	}

	return &Config{
		DatabaseURL:       dbURL,
		Port:              port,
		MaxGap:            maxGap,
		HeartbeatInterval: interval,
	}, nil
}
