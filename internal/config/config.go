package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	APIAddr          string
	DBDSN            string
	RedisAddr        string
	RedisPassword    string
	RedisDB          int
	ScrapeInterval   time.Duration
	RequestTimeout   time.Duration
	DedupeTTL        time.Duration
	MaxItems         int
	UserAgent        string
	EnableStubSource bool
}

func Load() Config {
	return Config{
		APIAddr:          getEnv("API_ADDR", ":8080"),
		DBDSN:            getEnv("DB_DSN", "postgres://scraper:scraper@localhost:5432/scraper?sslmode=disable"),
		RedisAddr:        getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:    getEnv("REDIS_PASSWORD", ""),
		RedisDB:          getInt("REDIS_DB", 0),
		ScrapeInterval:   time.Duration(getInt("SCRAPE_INTERVAL_SECONDS", 600)) * time.Second,
		RequestTimeout:   time.Duration(getInt("REQUEST_TIMEOUT_SECONDS", 20)) * time.Second,
		DedupeTTL:        time.Duration(getInt("DEDUPE_TTL_HOURS", 168)) * time.Hour,
		MaxItems:         getInt("MAX_ITEMS", 100),
		UserAgent:        getEnv("USER_AGENT", "go-scrapper/1.0 (+https://example.com)"),
		EnableStubSource: getBool("ENABLE_STUB_SOURCE", true),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getInt(key string, fallback int) int {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			return parsed
		}
	}
	return fallback
}

func getBool(key string, fallback bool) bool {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.ParseBool(value); err == nil {
			return parsed
		}
	}
	return fallback
}
