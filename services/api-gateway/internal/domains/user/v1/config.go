package v1

import "time"

type ClientTimeoutConfig struct {
	GetMe               time.Duration
	GetMyPermissions    time.Duration
	UpdateMe            time.Duration
	UploadAvatar        time.Duration
	ListUsers           time.Duration
	AdminGetUserById    time.Duration
	AdminCreateUser     time.Duration
	AdminUpdateUserById time.Duration
	DeleteUserById      time.Duration
}

type ClientTimeWaitConfig struct {
	GetMe               time.Duration
	GetMyPermissions    time.Duration
	UpdateMe            time.Duration
	UploadAvatar        time.Duration
	ListUsers           time.Duration
	AdminGetUserById    time.Duration
	AdminCreateUser     time.Duration
	AdminUpdateUserById time.Duration
	DeleteUserById      time.Duration
}
