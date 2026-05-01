package v1

import "time"

type ClientTimeoutConfig struct {
	ListRoles              time.Duration
	CreateRole             time.Duration
	GetRoleById            time.Duration
	UpdateRole             time.Duration
	SoftDeleteRole         time.Duration
	RestoreRole            time.Duration
	ReplaceRolePermissions time.Duration
	ListUsersByRole        time.Duration
	AssignUserRole         time.Duration
}

type ClientTimeWaitConfig struct {
	ListRoles              time.Duration
	CreateRole             time.Duration
	GetRoleById            time.Duration
	UpdateRole             time.Duration
	SoftDeleteRole         time.Duration
	RestoreRole            time.Duration
	ReplaceRolePermissions time.Duration
	ListUsersByRole        time.Duration
	AssignUserRole         time.Duration
}
