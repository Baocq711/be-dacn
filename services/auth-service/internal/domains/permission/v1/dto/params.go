package dto

import (
	"github.com/google/uuid"
)

type CountPermissionsParams struct {
	Resource *string
	Action   *string
	Code     *string
	IsActive *bool
	Search   *string
}

type CreatePermissionParams struct {
	Resource    string
	Action      string
	Name        string
	Description *string
	IsSystem    bool
	IsActive    bool
	CreatedBy   *uuid.UUID
	UpdatedBy   *uuid.UUID
}

type GetPermissionByIdParams struct {
	PermissionId uuid.UUID
}

type GetPermissionsByCodesParams struct {
	Codes []string
}

type ListPermissionsParams struct {
	Resource    *string
	Action      *string
	Code        *string
	IsActive    *bool
	Search      *string
	OrderBy     string
	OrderDir    string
	OffsetValue int64
	LimitValue  int64
}

type RestorePermissionParams struct {
	UpdatedBy    *uuid.UUID
	PermissionId uuid.UUID
}

type SoftDeletePermissionParams struct {
	DeletedBy    *uuid.UUID
	PermissionId uuid.UUID
}

type UpdatePermissionParams struct {
	Name         *string
	Description  *string
	IsActive     *bool
	UpdatedBy    *uuid.UUID
	PermissionId uuid.UUID
}

type ListRoleIdsByPermissionIdParams struct {
	PermissionId uuid.UUID
}
