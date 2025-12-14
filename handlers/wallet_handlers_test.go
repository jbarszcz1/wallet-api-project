package handlers

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
	"wallet-api/config"
	"wallet-api/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupTestDB(t *testing.T) *gorm.DB {
	cfg, err := config.LoadTestConfig()
	if err != nil {
		t.Fatalf("Failed to load test config: %v", err)
	}

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	db.Migrator().DropTable(&models.Wallet{})
	if err := db.AutoMigrate(&models.Wallet{}); err != nil {
		t.Fatalf("Failed to migrate: %v", err)
	}

	return db
}

func TestBasicTransfer(t *testing.T) {
	db := setupTestDB(t)
	resolver := &Resolver{DB: db}
	ctx := context.Background()

	wallet := models.Wallet{
		Address: "0x1111111111111111111111111111111111111111",
		Balance: 1000,
	}
	db.Create(&wallet)

	t.Run("Successful transfer", func(t *testing.T) {
		resp, err := resolver.Transfer(ctx,
			"0x1111111111111111111111111111111111111111",
			"0x2222222222222222222222222222222222222222",
			100)

		if err != nil {
			t.Fatalf("Transfer error: %v", err)
		}
		if resp.Error != nil {
			t.Fatalf("Transfer returned error: %s", *resp.Error)
		}
		if resp.Balance != 900 {
			t.Errorf("Expected balance 900, got %d", resp.Balance)
		}
	})

	t.Run("Insufficient balance", func(t *testing.T) {
		resp, err := resolver.Transfer(ctx,
			"0x1111111111111111111111111111111111111111",
			"0x3333333333333333333333333333333333333333",
			2000)

		if err != nil {
			t.Fatalf("Transfer error: %v", err)
		}
		if resp.Error == nil {
			t.Fatal("Expected 'insufficient balance' error")
		}
		if *resp.Error != "insufficient balance" {
			t.Errorf("Expected 'insufficient balance', got: %s", *resp.Error)
		}
	})
}

func TestRaceCondition(t *testing.T) {
	db := setupTestDB(t)
	resolver := &Resolver{DB: db}
	ctx := context.Background()

	testWallet := "0xAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	sourceWallet := "0xBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB"
	target1 := "0xCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCC"
	target2 := "0xDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD"

	db.Create(&models.Wallet{Address: testWallet, Balance: 10})
	db.Create(&models.Wallet{Address: sourceWallet, Balance: 100})

	var wg sync.WaitGroup
	barrier := make(chan struct{})

	results := make([]string, 3)

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-barrier
		resp, _ := resolver.Transfer(ctx, sourceWallet, testWallet, 1)
		if resp.Error == nil {
			results[0] = "+1 ACCEPTED"
		} else {
			results[0] = "+1 REJECTED"
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-barrier
		resp, _ := resolver.Transfer(ctx, testWallet, target1, 4)
		if resp.Error == nil {
			results[1] = "-4 ACCEPTED"
		} else {
			results[1] = "-4 REJECTED"
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-barrier
		resp, _ := resolver.Transfer(ctx, testWallet, target2, 7)
		if resp.Error == nil {
			results[2] = "-7 ACCEPTED"
		} else {
			results[2] = "-7 REJECTED"
		}
	}()

	time.Sleep(50 * time.Millisecond)
	close(barrier)
	wg.Wait()

	var finalWallet models.Wallet
	db.Where("address = ?", testWallet).First(&finalWallet)

	t.Logf("Results:")
	t.Logf("  %s", results[0])
	t.Logf("  %s", results[1])
	t.Logf("  %s", results[2])
	t.Logf("Final balance: %d", finalWallet.Balance)

	if finalWallet.Balance < 0 {
		t.Fatalf("ERROR: Balance is negative: %d", finalWallet.Balance)
	}
	t.Logf("Balance is non-negative")
}

func TestConcurrentTransfers(t *testing.T) {
	db := setupTestDB(t)
	resolver := &Resolver{DB: db}
	ctx := context.Background()

	source := "0xEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE"
	db.Create(&models.Wallet{Address: source, Balance: 10000})

	numTransfers := 50
	amount := int64(100)
	var wg sync.WaitGroup
	successCount := 0
	var mu sync.Mutex

	for i := 0; i < numTransfers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			target := fmt.Sprintf("0x%040d", idx)
			resp, err := resolver.Transfer(ctx, source, target, amount)

			mu.Lock()
			if err == nil && resp.Error == nil {
				successCount++
			}
			mu.Unlock()
		}(i)
	}

	wg.Wait()

	var finalWallet models.Wallet
	db.Where("address = ?", source).First(&finalWallet)

	expectedBalance := 10000 - (int64(successCount) * amount)

	t.Logf("Initial balance: 10000")
	t.Logf("Successful transfers: %d", successCount)
	t.Logf("Final balance: %d", finalWallet.Balance)
	t.Logf("Expected balance: %d", expectedBalance)

	if finalWallet.Balance != expectedBalance {
		t.Errorf("Balance mismatch! Expected %d, got %d", expectedBalance, finalWallet.Balance)
	}
	if finalWallet.Balance < 0 {
		t.Errorf("Balance is negative: %d", finalWallet.Balance)
	}
}
