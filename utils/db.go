package utils

import (
	"fmt"
	"time"
	"wallet-api/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB(config *config.Config) error {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		config.DBHost, config.DBPort, config.DBUser, config.DBPassword, config.DBName)

	var err error
	maxRetries := 10
	retryDelay := 3 * time.Second

	for i := 0; i < maxRetries; i++ {
		DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err == nil {
			fmt.Println("Successfully connected to database")
			return nil
		}
		fmt.Printf("Failed to connect to database (attempt %d/%d): %v\n", i+1, maxRetries, err)

		if i < maxRetries-1 {
			fmt.Printf("Retrying in %v ...\n", retryDelay)
			time.Sleep(retryDelay)
		}
	}
	return fmt.Errorf("failed to connect to database after %d attempts: %w", maxRetries, err)
}
