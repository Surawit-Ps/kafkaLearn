package service

import (
	"consumer/core/entity"
	"consumer/core/ports"
)

type BankAccountServiceImpl struct {
	repo ports.BankAccountRepository
}

func NewBankAccountService(repo ports.BankAccountRepository) *BankAccountServiceImpl {
	return &BankAccountServiceImpl{repo: repo}
}

func (s *BankAccountServiceImpl) OpenAccount(bk entity.BankAccount) error {
	return s.repo.Save(bk)
}

func (s *BankAccountServiceImpl) DepositMoney(id string, amount float64) error {
	account, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	account.Balance += amount
	return s.repo.Save(account)
}

func (s *BankAccountServiceImpl) WithdrawMoney(id string, amount float64) error {
	account, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	if account.Balance < amount {
		return nil 
	}

	account.Balance -= amount
	return s.repo.Save(account)
}

func (s *BankAccountServiceImpl) CloseAccount(id string) error {
	return s.repo.Delete(id)
}


