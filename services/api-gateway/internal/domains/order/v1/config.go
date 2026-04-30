package v1

import "time"

type ClientTimeoutConfig struct {
	CreateOrder                time.Duration
	CreateExchangeOrder        time.Duration
	CreateReturnOrder          time.Duration
	GetOrder                   time.Duration
	GetOrderRelationsByOrderId time.Duration
	ListMyOrders               time.Duration
	CancelOrder                time.Duration
	ListOrders                 time.Duration
	UpdateOrderStatus          time.Duration
	SoftDeleteOrder            time.Duration
	RestoreOrder               time.Duration
}

type ClientTimeWaitConfig struct {
	CreateOrder                time.Duration
	CreateExchangeOrder        time.Duration
	CreateReturnOrder          time.Duration
	GetOrder                   time.Duration
	GetOrderRelationsByOrderId time.Duration
	ListMyOrders               time.Duration
	CancelOrder                time.Duration
	ListOrders                 time.Duration
	UpdateOrderStatus          time.Duration
	SoftDeleteOrder            time.Duration
	RestoreOrder               time.Duration
}
