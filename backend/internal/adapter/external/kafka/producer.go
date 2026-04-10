package kafka

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"
)

// Topic names
const (
	TopicUserEvents          = "stellara.user.events"
	TopicChartComputed       = "stellara.chart.computed"
	TopicFriendshipEvents    = "stellara.friendship.events"
	TopicSubscriptionEvents  = "stellara.subscription.events"
	TopicNotifTransit        = "stellara.notifications.transit"
	TopicNotifSocial         = "stellara.notifications.social"
	TopicNotifDaily          = "stellara.notifications.daily"
	TopicNotifChaos          = "stellara.notifications.chaos"
	TopicNotifDispatch       = "stellara.notifications.dispatch"
	TopicAnalyticsScreenView = "stellara.analytics.screen_views"
	TopicAnalyticsActions    = "stellara.analytics.actions"
)

type Producer struct {
	writer *kafka.Writer
}

func NewProducer(brokers []string) *Producer {
	w := &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Balancer:     &kafka.Hash{},
		BatchTimeout: 10 * time.Millisecond,
		RequiredAcks: kafka.RequireOne,
	}
	return &Producer{writer: w}
}

func (p *Producer) Close() error {
	return p.writer.Close()
}

type Event struct {
	Type      string      `json:"type"`
	UserID    string      `json:"user_id"`
	Payload   interface{} `json:"payload"`
	Timestamp time.Time   `json:"timestamp"`
}

func (p *Producer) Publish(ctx context.Context, topic, key string, event Event) error {
	event.Timestamp = time.Now()

	data, err := json.Marshal(event)
	if err != nil {
		return err
	}

	msg := kafka.Message{
		Topic: topic,
		Key:   []byte(key),
		Value: data,
	}

	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		slog.Error("failed to publish kafka message", "topic", topic, "error", err)
		return err
	}

	slog.Debug("kafka message published", "topic", topic, "key", key)
	return nil
}

// Convenience methods
func (p *Producer) PublishUserEvent(ctx context.Context, userID, eventType string, payload interface{}) error {
	return p.Publish(ctx, TopicUserEvents, userID, Event{
		Type:    eventType,
		UserID:  userID,
		Payload: payload,
	})
}

func (p *Producer) PublishChartComputed(ctx context.Context, userID string, chartData interface{}) error {
	return p.Publish(ctx, TopicChartComputed, userID, Event{
		Type:    "chart.computed",
		UserID:  userID,
		Payload: chartData,
	})
}

func (p *Producer) PublishFriendshipEvent(ctx context.Context, userID, eventType string, payload interface{}) error {
	return p.Publish(ctx, TopicFriendshipEvents, userID, Event{
		Type:    eventType,
		UserID:  userID,
		Payload: payload,
	})
}

func (p *Producer) PublishNotification(ctx context.Context, topic, userID string, notification interface{}) error {
	return p.Publish(ctx, topic, userID, Event{
		Type:    "notification",
		UserID:  userID,
		Payload: notification,
	})
}
