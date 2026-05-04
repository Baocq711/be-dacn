package v1

import "time"

type ClientTimeoutConfig struct {
	GetMe            time.Duration
	GetMyPermissions time.Duration
	UpdateMe         time.Duration
	UploadAvatar     time.Duration
}

type ClientTimeWaitConfig struct {
	GetMe            time.Duration
	GetMyPermissions time.Duration
	UpdateMe         time.Duration
	UploadAvatar     time.Duration
}
