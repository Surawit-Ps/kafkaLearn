package ports

import "consumer/core/entity"


type BankAccountRepository interface{
	Save(entity.BankAccount)error
	GetByID(id string)(entity.BankAccount,error)
	Delete(id string)error
}

type BankAccountService interface{
	OpenAccount(bk entity.BankAccount)error
	DepositMoney(id string,amount float64)error
	WithdrawMoney(id string,amount float64)error
	CloseAccount(id string)error

}