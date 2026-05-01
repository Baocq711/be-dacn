package dto

import (
	"time"

	"github.com/google/uuid"
)

type AssignUserRoleResult struct {
	UserId    uuid.UUID
	Email     string
	Name      *string
	Avatar    *string
	RoleId    uuid.UUID
	RoleCode  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type CreateRoleResult struct {
	RoleId      uuid.UUID
	Code        string
	Name        string
	Description *string
	IsSystem    bool
	IsActive    bool
	CreatedBy   *uuid.UUID
	UpdatedBy   *uuid.UUID
	DeletedBy   *uuid.UUID
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
}

type GetRoleByCodeResult struct {
	RoleId      uuid.UUID
	Code        string
	Name        string
	Description *string
	IsSystem    bool
	IsActive    bool
	CreatedBy   *uuid.UUID
	UpdatedBy   *uuid.UUID
	DeletedBy   *uuid.UUID
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
}

type GetRoleByIdResult struct {
	RoleId      uuid.UUID
	Code        string
	Name        string
	Description *string
	IsSystem    bool
	IsActive    bool
	CreatedBy   *uuid.UUID
	UpdatedBy   *uuid.UUID
	DeletedBy   *uuid.UUID
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
}

type GetUserRoleResult struct {
	UserId       uuid.UUID
	RoleId       uuid.UUID
	RoleCode     string
	RoleIsActive bool
}

type ListRolesResult struct {
	RoleId          uuid.UUID
	Code            string
	Name            string
	Description     *string
	IsSystem        bool
	IsActive        bool
	CreatedBy       *uuid.UUID
	UpdatedBy       *uuid.UUID
	DeletedBy       *uuid.UUID
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       *time.Time
	PermissionCount int64
}

type ListUsersByRoleResult struct {
	UserId    uuid.UUID
	Email     string
	Name      *string
	Avatar    *string
	RoleId    uuid.UUID
	RoleCode  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type RestoreRoleResult struct {
	RoleId      uuid.UUID
	Code        string
	Name        string
	Description *string
	IsSystem    bool
	IsActive    bool
	CreatedBy   *uuid.UUID
	UpdatedBy   *uuid.UUID
	DeletedBy   *uuid.UUID
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
}

type UpdateRoleResult struct {
	RoleId      uuid.UUID
	Code        string
	Name        string
	Description *string
	IsSystem    bool
	IsActive    bool
	CreatedBy   *uuid.UUID
	UpdatedBy   *uuid.UUID
	DeletedBy   *uuid.UUID
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
}

type ListPermissionsByRoleIdResult struct {
	PermissionId uuid.UUID
	Code         *string
	Resource     string
	Action       string
	Name         string
	Description  *string
	IsSystem     bool
	IsActive     bool
	CreatedBy    *uuid.UUID
	UpdatedBy    *uuid.UUID
	DeletedBy    *uuid.UUID
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    *time.Time
}
