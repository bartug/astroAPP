package kafka

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/segmentio/kafka-go"
)

type MessageHandler func(ctx context.Context, event Event) error

type Consumer struct {
	reader  *kafka.Reader
	handler MessageHandler
}

func NewConsumer(brokers []string, topic, groupID string, handler MessageHandler) *Consumer {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		Topic:    topic,
		GroupID:  groupID,
		MinBytes: 1,
		MaxBytes: 10e6, // 10MB
	})

	return &Consumer{
		reader:  r,
		handler: handler,
	}
}

func (c *Consumer) Start(ctx context.Context) {
	slog.Info("kafka consumer started", "topic", c.reader.Config().Topic, "group", c.reader.Config().GroupID)

	for {
		select {
		case <-ctx.Done():
			slog.Info("kafka consumer shutting down", "topic", c.reader.Config().Topic)
			c.reader.Close()
			return
		default:
			msg, err := c.reader.ReadMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				slog.Error("failed to read kafka message", "error", err)
				continue
			}

			var event Event
			if err := json.Unmarshal(msg.Value, &event); err != nil {
				slog.Error("failed to unmarshal kafka event", "error", err)
				continue
			}

			if err := c.handler(ctx, event); err != nil {
				slog.Error("failed to handle kafka event",
					"topic", msg.Topic,
					"type", event.Type,
					"error", err,
				)
			}
		}
	}
}

func (c *Consumer) Close() error {
	return c.reader.Close()
}

// ConsumerGroup manages multiple consumers
type ConsumerGroup struct {
	consumers []*Consumer
}

func NewConsumerGroup() *ConsumerGroup {
	return &ConsumerGroup{}
}

func (cg *ConsumerGroup) Add(consumer *Consumer) {
	cg.consumers = append(cg.consumers, consumer)
}

func (cg *ConsumerGroup) StartAll(ctx context.Context) {
	for _, c := range cg.consumers {
		go c.Start(ctx)
	}
}

func (cg *ConsumerGroup) CloseAll() {
	for _, c := range cg.consumers {
		c.Close()
	}
}
