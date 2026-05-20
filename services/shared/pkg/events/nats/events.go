package nats

import "time"

type OrderStatusChangedEvent struct {
	OrderId   string    `json:"orderId"`
	UserId    string    `json:"userId"`
	OldStatus string    `json:"oldStatus"`
	NewStatus string    `json:"newStatus"`
	Reason    *string   `json:"reason,omitempty"`
	OccurredAt time.Time `json:"occurredAt"`
}

type OrderCreatedEvent struct {
	OrderId     string    `json:"orderId"`
	UserId      string    `json:"userId"`
	FinalAmount int64     `json:"finalAmount"`
	OccurredAt  time.Time `json:"occurredAt"`
}

type PaymentEvent struct {
	OrderId    string    `json:"orderId"`
	UserId     string    `json:"userId"`
	PaymentId  string    `json:"paymentId"`
	Amount     int64     `json:"amount"`
	Method     string    `json:"method"`
	OccurredAt time.Time `json:"occurredAt"`
}

type OrderMailEvent struct {
	To         string    `json:"to"`
	OrderId    string    `json:"orderId"`
	UserName   string    `json:"userName,omitempty"`
	TotalAmount int64     `json:"totalAmount"`
	OccurredAt time.Time `json:"occurredAt"`
}

type NotificationPushEvent struct {
	NotificationId string    `json:"notificationId"`
	UserId         string    `json:"userId"`
	Type           string    `json:"type"`
	Title          string    `json:"title"`
	Body           string    `json:"body"`
	Data           string    `json:"data,omitempty"`
	OccurredAt     time.Time `json:"occurredAt"`
}
