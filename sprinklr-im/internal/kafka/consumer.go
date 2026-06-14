package kafka

import (
	"context"
	"crypto/tls"
	"log"
	"os"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl/plain"
)

type Consumer struct {
	reader *kafka.Reader
}

func NewConsumer(brokers []string, topic string, groupID string) *Consumer {

	var dialer *kafka.Dialer

	if os.Getenv("ENV") == "prod" {
		dialer = &kafka.Dialer{
			Timeout: 10 * time.Second,
			TLS:     &tls.Config{},
			SASLMechanism: plain.Mechanism{
				Username: os.Getenv("KAFKA_USER"),
				Password: os.Getenv("KAFKA_PASSWORD"),
			},
		}
	} else {
		dialer = &kafka.Dialer{
			Timeout: 10 * time.Second,
		}
	}

	return &Consumer{
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers: brokers,
			Topic:   topic,
			GroupID: groupID,
			Dialer:  dialer,
		}),
	}
}

func (c *Consumer) Start(ctx context.Context, handler func(key, value []byte)) {
	for {
		msg, err := c.reader.ReadMessage(ctx)
		if err != nil {
			log.Println("kafka read error:", err)
			continue
		}

		handler(msg.Key, msg.Value)
	}
}
