package handlers

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
	"wallet-api/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// setupTestDB creates a test database connection
func setupTestDB(t *testing.T) *gorm.DB {
	defaultDSN := "host=localhost port=5432 user=postgres password=postgres dbname=postgres sslmode=disable"
	defaultDB, err := gorm.Open(postgres.Open(defaultDSN), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to connect to default database: %v", err)
	}
	sqlDB, err := defaultDB.DB()
	if err != nil {
		t.Fatalf("Failed to get database instance: %v", err)
	}
	var exists bool
	err = sqlDB.QueryRow("SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = 'wallet_api_test')").Scan(&exists)
	if err != nil {
		t.Fatalf("Failed to check if test database exists: %v", err)
	}

	if !exists {
		_, err = sqlDB.Exec("CREATE DATABASE wallet_api_test")
		if err != nil {
			t.Fatalf("Failed to create test database: %v", err)
		}
		t.Log("Created test database: wallet_api_test")
	}

	sqlDB.Close()

	testDSN := "host=localhost port=5432 user=postgres password=postgres dbname=wallet_api_test sslmode=disable"
	db, err := gorm.Open(postgres.Open(testDSN), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent), // Wyłączone logi GORM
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
			t.Fatalf("Błąd transferu: %v", err)
		}
		if resp.Error != nil {
			t.Fatalf("Transfer zwrócił błąd: %s", *resp.Error)
		}
		if resp.Balance != 900 {
			t.Errorf("Oczekiwano balansu 900, otrzymano %d", resp.Balance)
		}
	})

	t.Run("Insufficient balance", func(t *testing.T) {
		resp, err := resolver.Transfer(ctx,
			"0x1111111111111111111111111111111111111111",
			"0x3333333333333333333333333333333333333333",
			2000)

		if err != nil {
			t.Fatalf("Błąd transferu: %v", err)
		}
		if resp.Error == nil {
			t.Fatal("Oczekiwano błędu 'insufficient balance'")
		}
		if *resp.Error != "insufficient balance" {
			t.Errorf("Oczekiwano 'insufficient balance', otrzymano: %s", *resp.Error)
		}
	})
}

func TestRaceCondition(t *testing.T) {
	db := setupTestDB(t)
	resolver := &Resolver{DB: db}
	ctx := context.Background()

	testWallet := "0xAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"   // portfel testowy z 10 tokenami
	sourceWallet := "0xBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB" // skąd przyjdzie +1
	target1 := "0xCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCC"      // gdzie pójdzie -4
	target2 := "0xDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD"      // gdzie pójdzie -7

	db.Create(&models.Wallet{Address: testWallet, Balance: 10})
	db.Create(&models.Wallet{Address: sourceWallet, Balance: 100})

	// Uruchom 3 jednoczesne transfery
	var wg sync.WaitGroup
	barrier := make(chan struct{}) // bariera do synchronizacji startu

	results := make([]string, 3)

	// Transfer 1: +1 token
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-barrier
		resp, _ := resolver.Transfer(ctx, sourceWallet, testWallet, 1)
		if resp.Error == nil {
			results[0] = " +1 ACCEPTED"
		} else {
			results[0] = " +1 REJECTED"
		}
	}()

	// Transfer 2: -4 tokeny
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-barrier
		resp, _ := resolver.Transfer(ctx, testWallet, target1, 4)
		if resp.Error == nil {
			results[1] = " -4 ACCEPTED"
		} else {
			results[1] = " -4 REJECTED"
		}
	}()

	// Transfer 3: -7 tokenów
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-barrier
		resp, _ := resolver.Transfer(ctx, testWallet, target2, 7)
		if resp.Error == nil {
			results[2] = " -7 ACCEPTED"
		} else {
			results[2] = " -7 REJECTED"
		}
	}()

	time.Sleep(50 * time.Millisecond)
	close(barrier) // wystartuj wszystkie jednocześnie
	wg.Wait()

	var finalWallet models.Wallet
	db.Where("address = ?", testWallet).First(&finalWallet)

	t.Logf("Wyniki:")
	t.Logf("  %s", results[0])
	t.Logf("  %s", results[1])
	t.Logf("  %s", results[2])
	t.Logf("Końcowy balans: %d", finalWallet.Balance)

	if finalWallet.Balance < 0 {
		t.Fatalf(" BŁĄD: Balans jest ujemny: %d", finalWallet.Balance)
	}
	t.Logf(" Balans nie jest ujemny")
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

	t.Logf("Początkowy balans: 10000")
	t.Logf("Udane transfery: %d", successCount)
	t.Logf("Końcowy balans: %d", finalWallet.Balance)
	t.Logf("Oczekiwany balans: %d", expectedBalance)

	if finalWallet.Balance != expectedBalance {
		t.Errorf("Niezgodność balansu! Oczekiwano %d, otrzymano %d", expectedBalance, finalWallet.Balance)
	}
	if finalWallet.Balance < 0 {
		t.Errorf("Balans jest ujemny: %d", finalWallet.Balance)
	}
}
