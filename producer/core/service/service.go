package service

import (
	"producer/core/entity"
	"producer/events"
	"producer/core/ports"
)

type BankAccountServiceImpl struct {
	eventProducer ports.EventProducer
}

func NewBankAccountService(eventProducer ports.EventProducer) *BankAccountServiceImpl {
	return &BankAccountServiceImpl{eventProducer: eventProducer}
}

func (s *BankAccountServiceImpl) OpenAccount(account entity.BankAccount) error {
	event := events.OpenBankAccountEvent{
		AccountID: account.AccountID,
		Owner:     account.Owner,
		Balance:   account.Balance,
	}
	return s.eventProducer.Produce(event)
}

func (s *BankAccountServiceImpl) DepositMoney(id string, amount float64) error {
	event := events.DepositMoneyEvent{
		AccountID: id,
		Amount:    amount,
	}
	return s.eventProducer.Produce(event)
}

func (s *BankAccountServiceImpl) WithdrawMoney(id string, amount float64) error {
	event := events.WithdrawMoneyEvent{
		AccountID: id,
		Amount:    amount,
	}
	return s.eventProducer.Produce(event)
}

func (s *BankAccountServiceImpl) CloseAccount(id string) error {
	event := events.CloseBankAccountEvent{
		AccountID: id,
	}
	return s.eventProducer.Produce(event)
}