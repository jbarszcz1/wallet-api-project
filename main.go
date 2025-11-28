package main

import (
	"fmt"
	"log"
	"wallet-api/config"
	"wallet-api/models"
	"wallet-api/utils"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Connect to database
	if err := utils.ConnectDB(cfg); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Run migrations
	if err := models.Migrate(utils.DB); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize initial wallet with 1,000,000 BTP tokens
	initialWallet := models.Wallet{
		Address: "0x0000000000000000000000000000000000000000",
		Balance: 1000000,
	}

	result := utils.DB.FirstOrCreate(&initialWallet, models.Wallet{Address: initialWallet.Address})
	if result.Error != nil {
		log.Fatalf("Failed to create initial wallet: %v", result.Error)
	}

	fmt.Println("Application started successfully!")

	// TODO: Add GraphQL server here
}
