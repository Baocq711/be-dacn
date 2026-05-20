package nats

const (
	OrderStream        = "ORDER"
	NotificationStream = "NOTIFICATION"

	OrderEventCreated         = "order.event.created"
	OrderEventStatusChanged   = "order.event.status_changed"
	OrderEventCancelled       = "order.event.cancelled"
	OrderEventReturned        = "order.event.returned"
	OrderEventRefunded        = "order.event.refunded"
	PaymentEventSucceeded     = "payment.event.succeeded"
	PaymentEventFailed        = "payment.event.failed"

	NotificationPushPrefix  = "notification.push."
	NotificationPushForUser = "notification.push.user."

	MailOrderConfirmedSubject = "mail.order.confirmed"
	MailOrderShippedSubject   = "mail.order.shipped"
	MailOrderDeliveredSubject = "mail.order.delivered"
	MailOrderCancelledSubject = "mail.order.cancelled"
	MailOrderRefundedSubject  = "mail.order.refunded"
)
