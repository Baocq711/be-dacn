package nats

import (
	sharedEvents "github.com/Baocq711/be-dacn/shared/pkg/events/nats"
)

const (
	OrderStream = sharedEvents.OrderStream

	OrderEventCreated       = sharedEvents.OrderEventCreated
	OrderEventStatusChanged = sharedEvents.OrderEventStatusChanged
	OrderEventCancelled     = sharedEvents.OrderEventCancelled
	OrderEventReturned      = sharedEvents.OrderEventReturned
	OrderEventRefunded      = sharedEvents.OrderEventRefunded
	PaymentEventSucceeded   = sharedEvents.PaymentEventSucceeded
	PaymentEventFailed      = sharedEvents.PaymentEventFailed
)

type OrderCreatedEvent = sharedEvents.OrderCreatedEvent
type OrderStatusChangedEvent = sharedEvents.OrderStatusChangedEvent
type PaymentEvent = sharedEvents.PaymentEvent
