package controller

import (
	"encoding/json"
	"log"
	"reflect"
	"consumer/core/entity"
	"consumer/events"
	// "github.com/Shopify/sarama"
	"consumer/core/ports"
)

type EventHandler interface {
	Handle(topic string, payload []byte) 
}

type bankAccountHandler struct {
	service ports.BankAccountService
}

func NewBankAccountController(service ports.BankAccountService) EventHandler {
	return bankAccountHandler{service: service}
}

func (h bankAccountHandler) Handle(topic string, payload []byte) {
	switch topic {
	case reflect.TypeOf(events.OpenBankAccountEvent{}).Name():
		var event events.OpenBankAccountEvent
		if err := json.Unmarshal(payload, &event); err != nil {
			log.Printf("Failed to unmarshal OpenBankAccountEvent: %v", err)
			return
		}
		account := entity.BankAccount{
			AccountID: event.AccountID,
			Owner:     event.Owner,
			Balance:   event.Balance,
		}
		if err := h.service.OpenAccount(account); err != nil {
			log.Printf("Failed to open account: %v", err)
		}
	case reflect.TypeOf(events.DepositMoneyEvent{}).Name():
		var event events.DepositMoneyEvent
		if err := json.Unmarshal(payload, &event); err != nil {
			log.Printf("Failed to unmarshal DepositMoneyEvent: %v", err)
			return
		}
		if err := h.service.DepositMoney(event.AccountID, event.Amount); err != nil {
			log.Printf("Failed to deposit money: %v", err)
		}
	case reflect.TypeOf(events.WithdrawMoneyEvent{}).Name():
		var event events.WithdrawMoneyEvent
		if err := json.Unmarshal(payload, &event); err != nil {
			log.Printf("Failed to unmarshal WithdrawMoneyEvent: %v", err)
			return
		}

		if err := h.service.WithdrawMoney(event.AccountID, event.Amount); err != nil {
			log.Printf("Failed to withdraw money: %v", err)
		}
	case reflect.TypeOf(events.CloseBankAccountEvent{}).Name():
		var event events.CloseBankAccountEvent
		if err := json.Unmarshal(payload, &event); err != nil {
			log.Printf("Failed to unmarshal CloseBankAccountEvent: %v", err)
			return
		}
		if err := h.service.CloseAccount(event.AccountID); err != nil {
			log.Printf("Failed to close account: %v", err)
		}
	default:
		log.Printf("Unknown event topic: %s", topic)
	}

}