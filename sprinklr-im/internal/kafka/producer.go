package kafka

import (
	"context"
	"encoding/json"
	"log"
	"os"

	"crypto/tls"

	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl/plain"
)

type Producer struct {
	writer *kafka.Writer
}

func NewProducer(brokers []string) *Producer {

	transport := &kafka.Transport{}

	if os.Getenv("ENV") == "prod" {
		transport.TLS = &tls.Config{}

		transport.SASL = plain.Mechanism{
			Username: os.Getenv("KAFKA_USER"),
			Password: os.Getenv("KAFKA_PASSWORD"),
		}
	}

	return &Producer{
		writer: &kafka.Writer{
			Addr:      kafka.TCP(brokers...),
			Topic:     "incident-context-events",
			Balancer:  &kafka.LeastBytes{},
			Transport: transport,
		},
	}
}

func (p *Producer) Publish(ctx context.Context, key string, value interface{}) error {
	bytes, err := json.Marshal(value)
	if err != nil {
		return err
	}

	log.Printf("[kafka] publishing topic=%s key=%s bytes=%d", p.writer.Topic, key, len(bytes))
	if err := p.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(key),
		Value: bytes,
	}); err != nil {
		log.Printf("[kafka] publish failed topic=%s key=%s: %v", p.writer.Topic, key, err)
		return err
	}

	log.Printf("[kafka] published topic=%s key=%s", p.writer.Topic, key)
	return nil
}
