package events

import "reflect"

var Topics = []string{
	reflect.TypeOf(OpenBankAccountEvent{}).Name(),
	reflect.TypeOf(DepositMoneyEvent{}).Name(),
	reflect.TypeOf(WithdrawMoneyEvent{}).Name(),
	reflect.TypeOf(CloseBankAccountEvent{}).Name(),
}

type Event interface {
}
type OpenBankAccountEvent struct {
	AccountID string 
	Owner     string 
	Balance   float64
}

type DepositMoneyEvent struct {
	AccountID string 
	Amount    float64
}

type WithdrawMoneyEvent struct {
	AccountID string 
	Amount    float64
}

type CloseBankAccountEvent struct {
	AccountID string 
}