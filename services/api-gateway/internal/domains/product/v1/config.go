package v1

import "time"

type ClientTimeoutConfig struct {
	ListProducts         time.Duration
	CreateProduct        time.Duration
	GetProductById       time.Duration
	GetProductBySlug     time.Duration
	UpdateProduct        time.Duration
	DeleteProduct        time.Duration
	VirtualTryOn         time.Duration
	SearchProducts       time.Duration
	AutocompleteProducts time.Duration
}

type ClientTimeWaitConfig struct {
	ListProducts         time.Duration
	CreateProduct        time.Duration
	GetProductById       time.Duration
	GetProductBySlug     time.Duration
	UpdateProduct        time.Duration
	DeleteProduct        time.Duration
	VirtualTryOn         time.Duration
	SearchProducts       time.Duration
	AutocompleteProducts time.Duration
}
