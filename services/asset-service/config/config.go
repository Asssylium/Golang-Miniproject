package config

import "os"

type Config struct {
	Port           string
	DBDSN          string
	JWTSecret      string
	RedisAddr      string
	RedisPassword  string
	RabbitMQURL    string
	TeamServiceURL string
}

func Load() *Config {
	return &Config{
		Port:           getEnv("ASSET_SERVICE_PORT", "8003"),
		DBDSN:          getEnv("ASSET_DB_DSN", "host=localhost port=5432 user=postgres password=postgres dbname=asset_db sslmode=disable"),
		JWTSecret:      getEnv("JWT_SECRET", "changeme"),
		RedisAddr:      getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:  getEnv("REDIS_PASSWORD", ""),
		RabbitMQURL:    getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		TeamServiceURL: getEnv("TEAM_SERVICE_URL", "http://localhost:8002"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
