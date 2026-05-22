package outbound

import (
	"encoding/json"
	"reflect"
	"producer/events"
	"github.com/IBM/sarama"
	"producer/core/ports"
)

type kafkaProducer struct {
	producer sarama.SyncProducer
}

func NewKafkaProducer(producer sarama.SyncProducer) ports.EventProducer {
	return &kafkaProducer{producer: producer}
}

func (kp *kafkaProducer) Produce(event events.Event) error {
	topic := reflect.TypeOf(event).Name()
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	msg := &sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.ByteEncoder(payload),
	}
	_, _, err = kp.producer.SendMessage(msg)
	if err != nil{
		return err
	}

	return nil
}

