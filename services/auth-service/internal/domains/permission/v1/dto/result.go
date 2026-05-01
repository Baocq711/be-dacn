package dto

import (
	"time"

	"github.com/google/uuid"
)

type CreatePermissionResult struct {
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

type GetPermissionByIdResult struct {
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

type GetPermissionsByCodesResult struct {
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

type ListPermissionsResult struct {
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

type RestorePermissionResult struct {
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

type UpdatePermissionResult struct {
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
