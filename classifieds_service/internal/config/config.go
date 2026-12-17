package config

import "os"

type Config struct {
	HTTPPort     string
	GRPCPort     string
	PostgresURL  string
	RedisAddr    string
	KafkaBrokers []string
}

func LoadConfig() *Config {
	getEnv := func(k, fallback string) string {
		if v := os.Getenv(k); v != "" {
			return v
		}
		return fallback
	}

	return &Config{
		HTTPPort:     getEnv("HTTP_PORT", "8081"),
		GRPCPort:     getEnv("GRPC_PORT", "9081"),
		PostgresURL:  getEnv("DATABASE_URL", "postgres://user:password@postgres_classifieds:5432/classifieds_db?sslmode=disable"),
		RedisAddr:    getEnv("REDIS_ADDR", "redis:6379"),
		KafkaBrokers: []string{getEnv("KAFKA_BROKER", "kafka:9092")},
	}
}
