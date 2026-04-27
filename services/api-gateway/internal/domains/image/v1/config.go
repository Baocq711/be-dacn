package v1

import "time"

type ClientTimeoutConfig struct {
	UploadImages time.Duration
	DeleteImages time.Duration
}

type ClientTimeWaitConfig struct {
	UploadImages time.Duration
	DeleteImages time.Duration
}
