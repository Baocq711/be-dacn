package v1

import "time"

type ClientTimeoutConfig struct {
	ListPermissions      time.Duration
	CreatePermission     time.Duration
	GetPermissionById    time.Duration
	UpdatePermission     time.Duration
	SoftDeletePermission time.Duration
	RestorePermission    time.Duration
}

type ClientTimeWaitConfig struct {
	ListPermissions      time.Duration
	CreatePermission     time.Duration
	GetPermissionById    time.Duration
	UpdatePermission     time.Duration
	SoftDeletePermission time.Duration
	RestorePermission    time.Duration
}
