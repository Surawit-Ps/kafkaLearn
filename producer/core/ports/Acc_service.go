package ports

import ("producer/core/entity"
"producer/events")

type BankAccountService interface {
	OpenAccount(account entity.BankAccount) error
	DepositMoney(id string, amount float64) error
	WithdrawMoney(id string, amount float64) error
	CloseAccount(id string) error
}

type EventProducer interface {
	Produce(event events.Event) error
}