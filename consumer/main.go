package main

import (
	"consumer/adapter/controller"
	repository "consumer/adapter/repositpies"
	"consumer/core/service"
	"consumer/events"
	"context"
	"fmt"
	"log"
	"time"

	"github.com/IBM/sarama"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	db, err := gorm.Open(sqlite.Open("bank_accounts.db"), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	db.AutoMigrate(&repository.BankAccount{})

	repo := repository.NewBankAccountRepository(db)
	service := service.NewBankAccountService(repo)
	bankController := controller.NewBankAccountController(service)
	consumerHandler := controller.NewConsumerHandler(bankController)

	config := sarama.NewConfig()
	config.Version = sarama.V2_6_0_0
	config.Consumer.Return.Errors = true
	config.Consumer.Group.Rebalance.Strategy = sarama.BalanceStrategyRoundRobin
	config.Consumer.Group.Rebalance.Timeout = 60 * time.Second

	consumer, err := sarama.NewConsumerGroup([]string{"127.0.0.1:9092"}, "bank-account-consumer-group", config)
	if err != nil {
		log.Fatalf("Failed to create Kafka consumer group: %v", err)
	}
	defer consumer.Close()

	fmt.Println("Consumer started. Waiting for messages...")
	fmt.Printf("Subscribing to topics: %v\n", events.Topics)

	retries := 0
	maxRetries := 5
	for {
		if err := consumer.Consume(context.Background(), events.Topics, consumerHandler); err != nil {
			retries++
			log.Printf("Error consuming messages (attempt %d/%d): %v", retries, maxRetries, err)
			if retries >= maxRetries {
				log.Fatalf("Max retries reached")
			}
			time.Sleep(3 * time.Second)
		} else {
			retries = 0
		}
	}

	// topics := []string{
	// 	fmt.Sprintf("%T", events.OpenBankAccountEvent{}),
	// 	fmt.Sprintf("%T", events.DepositMoneyEvent{}),
	// 	fmt.Sprintf("%T", events.WithdrawMoneyEvent{}),
	// 	fmt.Sprintf("%T", events.CloseBankAccountEvent{}),
	// }
	// for _, topic := range topics {
	// 	partitionConsumer, err := consumer.ConsumePartition(topic, 0, sarama.OffsetNewest)
	// 	if err != nil {
	// 		log.Printf("Failed to consume topic %s: %v", topic, err)
	// 		continue
	// 	}
	// 	go func(pc sarama.PartitionConsumer) {
	// 		for message := range pc.Messages() {
	// 			controller.Handle(message.Topic, message.Value)
	// 			log.Printf("Processed message from topic %s: %s", message.Topic, string(message.Value))
	// 		}
	// 	}(partitionConsumer)
	// }
	// select {}
}
