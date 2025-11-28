package utils

import (
	"fmt"
	"time"
	"wallet-api/config"

	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/postgres"
)

var DB *gorm.DB

func ConnectDB(config *config.Config) error {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		config.DBHost, config.DBPort, config.DBUser, config.DBPassword, config.DBName)

	var err error
	maxRetries := 10
	retryDelay := 3 * time.Second

	for i := 0; i < maxRetries; i++ {
		DB, err = gorm.Open("postgres", dsn)
		if err == nil {
			fmt.Println("Succesfully connected to database")
			return nil
		}
		fmt.Printf("Failed to connect to database (attempt %d/%d): %v\n", i+1, maxRetries, err)

		if i < maxRetries-1 {
			fmt.Printf("Retrying in %v ...\n", retryDelay)
			time.Sleep(retryDelay)
		}
	}
	return fmt.Errorf("Failed to connect to database after %d attempts: %w", maxRetries, err)
}
