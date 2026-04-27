package v1

import "time"

type ClientTimeoutConfig struct {
	GetActiveFlashSales time.Duration
	ListFlashSales      time.Duration
	CreateFlashSale     time.Duration
	GetFlashSaleById    time.Duration
	UpdateFlashSale     time.Duration
	DeleteFlashSale     time.Duration
}

type ClientTimeWaitConfig struct {
	GetActiveFlashSales time.Duration
	ListFlashSales      time.Duration
	CreateFlashSale     time.Duration
	GetFlashSaleById    time.Duration
	UpdateFlashSale     time.Duration
	DeleteFlashSale     time.Duration
}
