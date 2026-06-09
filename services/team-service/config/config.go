package config

import "os"

type Config struct {
	Port          string
	DBDSN         string
	JWTSecret     string
	RedisAddr     string
	RedisPassword string
	RabbitMQURL   string
	AuthServiceURL string
}

func Load() *Config {
	return &Config{
		Port:           getEnv("TEAM_SERVICE_PORT", "8002"),
		DBDSN:          getEnv("TEAM_DB_DSN", "host=localhost port=5432 user=postgres password=postgres dbname=team_db sslmode=disable"),
		JWTSecret:      getEnv("JWT_SECRET", "changeme"),
		RedisAddr:      getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:  getEnv("REDIS_PASSWORD", ""),
		RabbitMQURL:    getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		AuthServiceURL: getEnv("AUTH_SERVICE_URL", "http://localhost:8001"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
