package v1

import "time"

type ClientTimeoutConfig struct {
	AddToCart      time.Duration
	GetCart        time.Duration
	GetAllCarts    time.Duration
	UpdateCartItem time.Duration
	RemoveFromCart time.Duration
	ClearCart      time.Duration
}

type ClientTimeWaitConfig struct {
	AddToCart      time.Duration
	GetCart        time.Duration
	GetAllCarts    time.Duration
	UpdateCartItem time.Duration
	RemoveFromCart time.Duration
	ClearCart      time.Duration
}
