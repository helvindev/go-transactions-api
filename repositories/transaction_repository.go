package repositories

import (
	"go-transactions-api/models"

	"gorm.io/gorm"
)

type TransactionRepository interface {
	Create(transaction *models.Transaction) error
	FindByUserID(userID string) ([]*models.Transaction, error)
}

type transactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) TransactionRepository {
	return &transactionRepository{db: db}
}

func (r *transactionRepository) Create(transaction *models.Transaction) error {
	if err := r.db.Create(transaction).Error; err != nil {
		return err
	}
	return nil
}

func (r *transactionRepository) FindByUserID(userID string) ([]*models.Transaction, error) {
	var transactions []*models.Transaction
	if err := r.db.Where("user_id = ?", userID).Order("created_date desc").Find(&transactions).Error; err != nil {
		return nil, err
	}
	return transactions, nil
}
