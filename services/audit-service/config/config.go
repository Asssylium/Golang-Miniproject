package config

import "os"

type Config struct {
	DBDSN       string
	RabbitMQURL string
}

func Load() *Config {
	return &Config{
		DBDSN:       getEnv("AUDIT_DB_DSN", "host=localhost port=5432 user=postgres password=postgres dbname=audit_db sslmode=disable"),
		RabbitMQURL: getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
