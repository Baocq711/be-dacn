package v1

import "time"

type ClientTimeoutConfig struct {
	GetWishlist        time.Duration
	AddToWishlist      time.Duration
	RemoveFromWishlist time.Duration
}

type ClientTimeWaitConfig struct {
	GetWishlist        time.Duration
	AddToWishlist      time.Duration
	RemoveFromWishlist time.Duration
}
