package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all configuration for the application
type Config struct {
	Database DatabaseConfig
	Redis    RedisConfig
	RabbitMQ RabbitMQConfig
	JWT      JWTConfig
	Server   ServerConfig
	Services ServicesConfig
}

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
}

// RedisConfig holds Redis configuration
type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int
}

// RabbitMQConfig holds RabbitMQ configuration
type RabbitMQConfig struct {
	Host     string
	Port     int
	User     string
	Password string
}

// JWTConfig holds JWT configuration
type JWTConfig struct {
	Secret               string
	AccessTokenExpiry    time.Duration
	RefreshTokenExpiry   time.Duration
}

// ServerConfig holds server configuration
type ServerConfig struct {
	Port string
}

// ServicesConfig holds service URLs for inter-service communication
type ServicesConfig struct {
	AuthServiceURL   string
	TeamServiceURL   string
	AssetServiceURL  string
	WorkerServiceURL string
}

// LoadConfig loads configuration from environment variables
func LoadConfig(service string) (*Config, error) {
	// Load .env file if it exists (for local development)
	_ = godotenv.Load()

	config := &Config{
		Database: DatabaseConfig{
			Host:     getEnv(fmt.Sprintf("%s_DB_HOST", service), "localhost"),
			Port:     getEnvAsInt(fmt.Sprintf("%s_DB_PORT", service), 5432),
			User:     getEnv(fmt.Sprintf("%s_DB_USER", service), "postgres"),
			Password: getEnv(fmt.Sprintf("%s_DB_PASSWORD", service), "postgres"),
			DBName:   getEnv(fmt.Sprintf("%s_DB_NAME", service), ""),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnvAsInt("REDIS_PORT", 6379),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       0,
		},
		RabbitMQ: RabbitMQConfig{
			Host:     getEnv("RABBITMQ_HOST", "localhost"),
			Port:     getEnvAsInt("RABBITMQ_PORT", 5672),
			User:     getEnv("RABBITMQ_USER", "guest"),
			Password: getEnv("RABBITMQ_PASSWORD", "guest"),
		},
		JWT: JWTConfig{
			Secret:               getEnv("JWT_SECRET", "your-secret-key-change-in-production"),
			AccessTokenExpiry:    parseDuration(getEnv("JWT_ACCESS_TOKEN_EXPIRY", "15m"), 15*time.Minute),
			RefreshTokenExpiry:   parseDuration(getEnv("JWT_REFRESH_TOKEN_EXPIRY", "168h"), 168*time.Hour),
		},
		Server: ServerConfig{
			Port: getEnv(fmt.Sprintf("%s_SERVICE_PORT", service), "8080"),
		},
		Services: ServicesConfig{
			AuthServiceURL:   getEnv("AUTH_SERVICE_URL", "http://localhost:8081"),
			TeamServiceURL:   getEnv("TEAM_SERVICE_URL", "http://localhost:8082"),
			AssetServiceURL:  getEnv("ASSET_SERVICE_URL", "http://localhost:8083"),
			WorkerServiceURL: getEnv("WORKER_SERVICE_URL", "http://localhost:8084"),
		},
	}

	return config, nil
}

// GetDSN returns database connection string
func (c *DatabaseConfig) GetDSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		c.Host, c.Port, c.User, c.Password, c.DBName,
	)
}

// GetRedisAddr returns Redis address
func (c *RedisConfig) GetRedisAddr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

// GetRabbitMQURL returns RabbitMQ connection URL
func (c *RabbitMQConfig) GetRabbitMQURL() string {
	return fmt.Sprintf("amqp://%s:%s@%s:%d/", c.User, c.Password, c.Host, c.Port)
}

// Helper functions
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func parseDuration(value string, defaultValue time.Duration) time.Duration {
	if duration, err := time.ParseDuration(value); err == nil {
		return duration
	}
	return defaultValue
}
