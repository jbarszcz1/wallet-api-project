package models

import (
	"gorm.io/gorm"
)

type Wallet struct {
	Address string `gorm:"primaryKey;type:varchar(42)"`
	Balance int64  `gorm:"not null;default:0;check:balance >= 0"`
}

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&Wallet{})
}
