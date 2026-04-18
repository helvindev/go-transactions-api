package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Transaction struct {
	ID              string    `gorm:"primaryKey;type:varchar(36)" json:"transaction_id"`
	UserID          string    `gorm:"type:varchar(36);index;not null" json:"user_id"`
	TransactionType string    `gorm:"type:varchar(20);not null" json:"transaction_type"`
	Amount          int64     `gorm:"not null" json:"amount"`
	Remarks         string    `gorm:"type:text" json:"remarks"`
	BalanceBefore   int64     `gorm:"not null" json:"balance_before"`
	BalanceAfter    int64     `gorm:"not null" json:"balance_after"`
	Status          string    `gorm:"type:varchar(50);not null" json:"status"`
	CreatedDate     time.Time `gorm:"autoCreateTime" json:"created_date"`
}

func (t *Transaction) BeforeCreate(tx *gorm.DB) error {
	if t.ID == "" {
		t.ID = uuid.New().String()
	}
	return nil
}

func (t *Transaction) TableName() string {
	return "transactions"
}
