package v1

import "time"

type ClientTimeoutConfig struct {
	GetPayment          time.Duration
	GetPaymentByOrderId time.Duration
	ListPayments        time.Duration
	UpdatePaymentMethod time.Duration
	UpdatePaymentStatus time.Duration
	RetryPayment        time.Duration
	CreatePaymentURL    time.Duration
	SoftDeletePayment   time.Duration
	RestorePayment      time.Duration
	RefundPayment       time.Duration
}

type ClientTimeWaitConfig struct {
	GetPayment          time.Duration
	GetPaymentByOrderId time.Duration
	ListPayments        time.Duration
	UpdatePaymentMethod time.Duration
	UpdatePaymentStatus time.Duration
	RetryPayment        time.Duration
	CreatePaymentURL    time.Duration
	SoftDeletePayment   time.Duration
	RestorePayment      time.Duration
	RefundPayment       time.Duration
}
