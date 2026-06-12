package processor

import (
	"context"
	"log"

	"github.com/segmentio/kafka-go"
)

type TriggerProcessor struct {
	reader *kafka.Reader
	writer *kafka.Writer
}

func (p *TriggerProcessor) Start(ctx context.Context) {
	for {
		msg, err := p.reader.ReadMessage(ctx)
		if err != nil {
			log.Println("kafka read error:", err)
			continue
		}

		// ✅ simple pass-through (can add batching later)
		err = p.writer.WriteMessages(ctx, kafka.Message{
			Key:   msg.Key,
			Value: msg.Value,
		})

		if err != nil {
			log.Println("trigger publish error:", err)
		}
	}
}
