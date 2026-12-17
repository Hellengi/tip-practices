package config

import (
	"log"
	"os"
	"time"
)

type Config struct {
	Addr       string
	Secret     []byte
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

func Load() Config {
	secret := os.Getenv("JWT_SECRET")
	if len(secret) < 32 {
		log.Fatal("JWT_SECRET is required and must be at least 32 characters")
	}
	return Config{
		Addr:       ":" + env("APP_PORT", "8080"),
		Secret:     []byte(secret),
		AccessTTL:  duration("ACCESS_TTL", "15m"),
		RefreshTTL: duration("REFRESH_TTL", "168h"),
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func duration(key, def string) time.Duration {
	d, err := time.ParseDuration(env(key, def))
	if err != nil {
		log.Fatalf("bad %s: %v", key, err)
	}
	return d
}
