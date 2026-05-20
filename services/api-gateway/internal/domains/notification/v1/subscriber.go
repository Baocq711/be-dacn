package v1

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/nats-io/nats.go/jetstream"

	sharedEvents "github.com/Baocq711/be-dacn/shared/pkg/events/nats"
)

type Subscriber struct {
	js     jetstream.JetStream
	store  *Store
	hub    *Hub
	logger *logger.Logger
}

func NewSubscriber(js jetstream.JetStream, store *Store, hub *Hub, l *logger.Logger) *Subscriber {
	return &Subscriber{js: js, store: store, hub: hub, logger: l}
}

func (s *Subscriber) Start(ctx context.Context) error {
	if _, err := s.js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
		Name:     sharedEvents.OrderStream,
		Subjects: []string{"order.event.*", "payment.event.*"},
	}); err != nil {
		return fmt.Errorf("ensure order stream: %w", err)
	}

	if err := s.startConsumer(ctx, "notification-order-status", sharedEvents.OrderEventStatusChanged, s.handleOrderStatusChanged); err != nil {
		return err
	}
	if err := s.startConsumer(ctx, "notification-order-created", sharedEvents.OrderEventCreated, s.handleOrderCreated); err != nil {
		return err
	}
	return nil
}

func (s *Subscriber) startConsumer(ctx context.Context, durable, subject string, handler func(jetstream.Msg)) error {
	consumer, err := s.js.CreateOrUpdateConsumer(ctx, sharedEvents.OrderStream, jetstream.ConsumerConfig{
		Durable:       durable,
		FilterSubject: subject,
		AckPolicy:     jetstream.AckExplicitPolicy,
	})
	if err != nil {
		return fmt.Errorf("create consumer %s: %w", durable, err)
	}
	if _, err := consumer.Consume(handler); err != nil {
		return fmt.Errorf("start consumer %s: %w", durable, err)
	}
	s.logger.Info("notification subscriber started", logger.Attr("subject", subject))
	return nil
}

func (s *Subscriber) handleOrderStatusChanged(msg jetstream.Msg) {
	var event sharedEvents.OrderStatusChangedEvent
	if err := json.Unmarshal(msg.Data(), &event); err != nil {
		s.logger.Error("unmarshal order status event", logger.Attr("error", err))
		_ = msg.Term()
		return
	}
	notification := &Notification{
		UserId: event.UserId,
		Type:   "ORDER_STATUS_CHANGED",
		Title:  "Đơn hàng cập nhật trạng thái",
		Body:   fmt.Sprintf("Đơn hàng %s đã chuyển từ %s sang %s", event.OrderId, event.OldStatus, event.NewStatus),
		Data:   fmt.Sprintf(`{"orderId":"%s","newStatus":"%s"}`, event.OrderId, event.NewStatus),
	}
	if err := s.store.Save(context.Background(), notification); err != nil {
		s.logger.Error("save notification", logger.Attr("error", err))
		_ = msg.Nak()
		return
	}
	s.hub.Broadcast(event.UserId, notification)
	_ = msg.Ack()
}

func (s *Subscriber) handleOrderCreated(msg jetstream.Msg) {
	var event sharedEvents.OrderCreatedEvent
	if err := json.Unmarshal(msg.Data(), &event); err != nil {
		s.logger.Error("unmarshal order created event", logger.Attr("error", err))
		_ = msg.Term()
		return
	}
	notification := &Notification{
		UserId: event.UserId,
		Type:   "ORDER_CREATED",
		Title:  "Đơn hàng đã được tạo",
		Body:   fmt.Sprintf("Đơn hàng %s đã được tạo, tổng tiền %d VND", event.OrderId, event.FinalAmount),
		Data:   fmt.Sprintf(`{"orderId":"%s","finalAmount":%d}`, event.OrderId, event.FinalAmount),
	}
	if err := s.store.Save(context.Background(), notification); err != nil {
		s.logger.Error("save notification", logger.Attr("error", err))
		_ = msg.Nak()
		return
	}
	s.hub.Broadcast(event.UserId, notification)
	_ = msg.Ack()
}
