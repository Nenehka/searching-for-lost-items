package config

import "os"

type Config struct {
	HTTPPort        string
	ClassifiedsGRPC string
	PostgresURL     string
	RedisAddr       string
	KafkaBrokers    []string
}

func LoadConfig() *Config {
	getEnv := func(k, fallback string) string {
		if v := os.Getenv(k); v != "" {
			return v
		}
		return fallback
	}

	return &Config{
		HTTPPort:        getEnv("HTTP_PORT", "8082"),
		ClassifiedsGRPC: getEnv("CLASSIFIEDS_GRPC", "classifieds_service:9081"),
		PostgresURL:     getEnv("DATABASE_URL", "postgres://user:password@postgres_search:5432/search_db?sslmode=disable"),
		RedisAddr:       getEnv("REDIS_ADDR", "redis:6379"),
		KafkaBrokers:    []string{getEnv("KAFKA_BROKER", "kafka:9092")},
	}
}
