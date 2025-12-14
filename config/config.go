package config

import (
	"fmt"
	"os"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
}

func LoadConfig() (*Config, error) {
	config := &Config{
		DBHost:     os.Getenv("DB_HOST"),
		DBPort:     os.Getenv("DB_PORT"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
	}

	if config.DBHost == "" || config.DBUser == "" || config.DBName == "" {
		return nil, fmt.Errorf("missing required environment variables")
	}

	return config, nil
}

func LoadTestConfig() (*Config, error) {
	config := &Config{
		DBHost:     getEnvOrDefault("DB_TEST_HOST", "localhost"),
		DBPort:     getEnvOrDefault("DB_TEST_PORT", "5433"),
		DBUser:     getEnvOrDefault("DB_TEST_USER", "postgres"),
		DBPassword: getEnvOrDefault("DB_TEST_PASSWORD", "postgres"),
		DBName:     getEnvOrDefault("DB_TEST_NAME", "wallet_api_test"),
	}

	return config, nil
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
