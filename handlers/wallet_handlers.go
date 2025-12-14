package handlers

import (
	"context"
	"fmt"
	"wallet-api/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Resolver struct {
	DB *gorm.DB
}

type TransferResponse struct {
	Balance int64
	Error   *string
}

func (r *Resolver) Transfer(ctx context.Context, fromAddress string, toAddress string, amount int64) (*TransferResponse, error) {
	if amount <= 0 {
		errMsg := "Amount must be positive"
		return &TransferResponse{Balance: 0, Error: &errMsg}, nil
	}

	if fromAddress == toAddress {
		errMsg := "Cannot transfer to the same address"
		return &TransferResponse{Balance: 0, Error: &errMsg}, nil
	}

	var finalBalance int64

	err := r.DB.Transaction(func(tx *gorm.DB) error {
		// DEADLOCK FIX: Always lock wallets in alphabetical order
		// This prevents circular wait conditions
		firstAddr, secondAddr := fromAddress, toAddress
		if fromAddress > toAddress {
			firstAddr, secondAddr = toAddress, fromAddress
		}

		// Lock wallets in consistent order
		var firstWallet, secondWallet models.Wallet

		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("address = ?", firstAddr).
			First(&firstWallet).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				if firstAddr == fromAddress {
					return fmt.Errorf("insufficient balance")
				}
			} else {
				return err
			}
		}

		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("address = ?", secondAddr).
			First(&secondWallet).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				if secondAddr == fromAddress {
					return fmt.Errorf("insufficient balance")
				}
			} else {
				return err
			}
		}

		var fromWallet models.Wallet
		if firstAddr == fromAddress {
			fromWallet = firstWallet
		} else {
			fromWallet = secondWallet
		}

		if fromWallet.Balance < amount {
			return fmt.Errorf("insufficient balance")
		}

		fromWallet.Balance -= amount
		if err := tx.Save(&fromWallet).Error; err != nil {
			return err
		}

		toWalletUpsert := models.Wallet{
			Address: toAddress,
			Balance: amount,
		}

		err := tx.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "address"}},
			DoUpdates: clause.Assignments(map[string]interface{}{
				"balance": gorm.Expr("wallets.balance + ?", amount),
			}),
		}).Create(&toWalletUpsert).Error

		if err != nil {
			return err
		}

		finalBalance = fromWallet.Balance
		return nil
	})

	if err != nil {
		errMsg := err.Error()
		return &TransferResponse{Balance: 0, Error: &errMsg}, nil
	}

	return &TransferResponse{Balance: finalBalance, Error: nil}, nil
}

func (r *Resolver) GetWallet(ctx context.Context, address string) (*models.Wallet, error) {
	var wallet models.Wallet
	if err := r.DB.Where("address = ?", address).First(&wallet).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("wallet not found")
		}
		return nil, err
	}
	return &wallet, nil
}
