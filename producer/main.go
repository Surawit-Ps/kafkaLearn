package main

import (
	"producer/adapter/inbound"
	"producer/adapter/outbound"
	"producer/core/service"

	"github.com/IBM/sarama"
	"github.com/gofiber/fiber/v2"
)

func main() {
	// Kafka producer setup
	config := sarama.NewConfig()
	config.Producer.Return.Successes = true
	config.Producer.Return.Errors = true
	producer, err := sarama.NewSyncProducer([]string{"localhost:9092"}, config)
	if err != nil {
		panic(err)
	}
	defer producer.Close()

	eventProducer := outbound.NewKafkaProducer(producer)
	service := service.NewBankAccountService(eventProducer)
	// Fiber setup
	app := fiber.New()
	handler := inbound.NewBankAccountHandler(service)
	app.Post("/accounts", handler.OpenAccount)
	app.Post("/accounts/:id/deposit", handler.DepositMoney)
	app.Post("/accounts/:id/withdraw", handler.WithdrawMoney)
	app.Delete("/accounts/:id", handler.CloseAccount)
	app.Listen(":8080")
}
