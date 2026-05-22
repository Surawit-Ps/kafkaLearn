package repository

import (
	"consumer/core/entity"
	"gorm.io/gorm"
	"github.com/google/uuid"

)

type BankAccountRepository struct {
	DB *gorm.DB
}

func NewBankAccountRepository(db *gorm.DB) *BankAccountRepository {
	return &BankAccountRepository{DB: db}
}

type BankAccount struct {
	AccountID string `gorm:"primaryKey"`
	Owner     string 
	Balance   float64
}

func entityToModel(account entity.BankAccount) BankAccount {
	return BankAccount{
		AccountID: account.AccountID,
		Owner:     account.Owner,
		Balance:   account.Balance,
	}
}

func modelToEntity(account BankAccount) entity.BankAccount {
	return entity.BankAccount{
		AccountID: account.AccountID,
		Owner:     account.Owner,
		Balance:   account.Balance,
	}
}

func (r *BankAccountRepository) Save(account entity.BankAccount) error {
	Aid := uuid.New().String()
	if account.AccountID == "" {
		account.AccountID = Aid
	}
	model := entityToModel(account)
	return r.DB.Save(&model).Error
}

func (r *BankAccountRepository) GetByID(id string) (entity.BankAccount, error) {
	var model BankAccount
	err := r.DB.First(&model, "account_id = ?", id).Error
	if err != nil {
		return entity.BankAccount{}, err
	}
	return modelToEntity(model), nil
}

func (r *BankAccountRepository) Delete(id string) error {
	return r.DB.Delete(&BankAccount{}, "account_id = ?", id).Error
}