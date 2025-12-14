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

// TestDeadlock - tests deadlock scenario (X→Y and Y→X simultaneously)
func TestDeadlock(t *testing.T) {
	db := setupTestDB(t)
	resolver := &Resolver{DB: db}
	ctx := context.Background()

	deadlockCount := 0
	totalIterations := 20

	for iteration := 0; iteration < totalIterations; iteration++ {
		// Create multiple wallet pairs to increase deadlock probability
		wallets := []string{
			"0xAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
			"0xBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB",
			"0xCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCC",
			"0xDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD",
		}

		// Reset database
		db.Migrator().DropTable(&models.Wallet{})
		db.AutoMigrate(&models.Wallet{})

		// Create wallets with balance
		for _, addr := range wallets {
			db.Create(&models.Wallet{Address: addr, Balance: 1000})
		}

		var wg sync.WaitGroup
		barrier := make(chan struct{})
		errorsMu := sync.Mutex{}
		errors := []error{}

		// Create circular transfers: A→B, B→C, C→D, D→A (increases deadlock chance)
		transfers := []struct{ from, to string }{
			{wallets[0], wallets[1]}, // A → B
			{wallets[1], wallets[2]}, // B → C
			{wallets[2], wallets[3]}, // C → D
			{wallets[3], wallets[0]}, // D → A (creates cycle!)
			{wallets[1], wallets[0]}, // B → A (reverse)
			{wallets[2], wallets[1]}, // C → B (reverse)
		}

		for _, transfer := range transfers {
			wg.Add(1)
			go func(from, to string) {
				defer wg.Done()
				<-barrier
				resp, err := resolver.Transfer(ctx, from, to, 10)

				errorsMu.Lock()
				if err != nil {
					errors = append(errors, err)
				} else if resp.Error != nil {
					errors = append(errors, fmt.Errorf("transfer error: %s", *resp.Error))
				}
				errorsMu.Unlock()
			}(transfer.from, transfer.to)
		}

		time.Sleep(10 * time.Millisecond)
		close(barrier)
		wg.Wait()

		// Check for deadlock errors
		for _, err := range errors {
			if contains(err.Error(), "deadlock") || contains(err.Error(), "40P01") {
				deadlockCount++
				t.Logf("Iteration %d: Deadlock detected! Error: %v", iteration, err)
				break
			}
		}
	}

	if deadlockCount > 0 {
		t.Errorf("Deadlock detected in %d out of %d iterations! This causes transaction failures.",
			deadlockCount, totalIterations)
		t.Logf("Deadlocks occurred: %d/%d (%.1f%%)", deadlockCount, totalIterations,
			float64(deadlockCount)/float64(totalIterations)*100)
	} else {
		t.Logf("No deadlocks detected in %d iterations (but they can still occur in production!)",
			totalIterations)
	}
}

// TestConcurrentTransfersToNewWallet - tests concurrent transfers to same new wallet
func TestConcurrentTransfersToNewWallet(t *testing.T) {
	db := setupTestDB(t)
	resolver := &Resolver{DB: db}
	ctx := context.Background()

	// Run test multiple times to catch race condition
	for iteration := 0; iteration < 10; iteration++ {
		t.Run(fmt.Sprintf("Iteration_%d", iteration), func(t *testing.T) {
			// Create unique addresses for this iteration
			wallet1 := fmt.Sprintf("0x1111111111111111111111111111111111111%03d", iteration)
			wallet2 := fmt.Sprintf("0x2222222222222222222222222222222222222%03d", iteration)
			wallet3 := fmt.Sprintf("0x3333333333333333333333333333333333333%03d", iteration)
			newWallet := fmt.Sprintf("0x9999999999999999999999999999999999999%03d", iteration)

			db.Create(&models.Wallet{Address: wallet1, Balance: 1000})
			db.Create(&models.Wallet{Address: wallet2, Balance: 1000})
			db.Create(&models.Wallet{Address: wallet3, Balance: 1000})

			var wg sync.WaitGroup
			barrier := make(chan struct{})
			results := make([]error, 3)

			// Transfer 1: wallet1 → newWallet (100)
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-barrier
				resp, err := resolver.Transfer(ctx, wallet1, newWallet, 100)
				if err != nil {
					results[0] = err
				} else if resp.Error != nil {
					results[0] = fmt.Errorf("transfer error: %s", *resp.Error)
				}
			}()

			// Transfer 2: wallet2 → newWallet (200) - simultaneously!
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-barrier
				resp, err := resolver.Transfer(ctx, wallet2, newWallet, 200)
				if err != nil {
					results[1] = err
				} else if resp.Error != nil {
					results[1] = fmt.Errorf("transfer error: %s", *resp.Error)
				}
			}()

			// Transfer 3: wallet3 → newWallet (300) - simultaneously!
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-barrier
				resp, err := resolver.Transfer(ctx, wallet3, newWallet, 300)
				if err != nil {
					results[2] = err
				} else if resp.Error != nil {
					results[2] = fmt.Errorf("transfer error: %s", *resp.Error)
				}
			}()

			time.Sleep(50 * time.Millisecond)
			close(barrier)
			wg.Wait()

			// Check results
			successCount := 0
			failCount := 0
			for i, err := range results {
				if err != nil {
					t.Logf("Transfer %d failed: %v", i+1, err)
					failCount++
					// Check if it's a unique constraint error
					if contains(err.Error(), "duplicate key") || contains(err.Error(), "unique constraint") {
						t.Errorf("UNIQUE CONSTRAINT ERROR detected on transfer %d: %v", i+1, err)
					}
				} else {
					successCount++
				}
			}

			// All 3 should succeed
			if successCount != 3 {
				t.Errorf("Expected all 3 transfers to succeed, but only %d succeeded", successCount)
			}

			// Check final balance of new wallet
			var finalNewWallet models.Wallet
			if err := db.Where("address = ?", newWallet).First(&finalNewWallet).Error; err != nil {
				t.Errorf("New wallet was not created: %v", err)
				return
			}

			expectedBalance := int64(600) // 100 + 200 + 300
			if finalNewWallet.Balance != expectedBalance {
				t.Errorf("New wallet balance should be %d, got %d (missed %d tokens!)",
					expectedBalance, finalNewWallet.Balance, expectedBalance-finalNewWallet.Balance)
			}
		})
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) &&
		(s[:len(substr)] == substr || s[len(s)-len(substr):] == substr ||
			containsMiddle(s, substr)))
}

func containsMiddle(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
