package dto

import (
	"github.com/google/uuid"
)

type AssignUserRoleParams struct {
	RoleId uuid.UUID
	UserId uuid.UUID
}

type CountListUsersByRoleParams struct {
	RoleId uuid.UUID
}

type CountRolesParams struct {
	Code     *string
	IsActive *bool
	Search   *string
}

type CountUsersByRoleIdParams struct {
	RoleId uuid.UUID
}

type CreateRoleParams struct {
	Code        string
	Name        string
	Description *string
	IsSystem    bool
	IsActive    bool
	CreatedBy   *uuid.UUID
	UpdatedBy   *uuid.UUID
}

type GetRoleByCodeParams struct {
	Code string
}

type GetRoleByIdParams struct {
	RoleId uuid.UUID
}

type GetUserRoleParams struct {
	UserId uuid.UUID
}

type ListRolesParams struct {
	IncludePermissionCount bool
	Code                   *string
	IsActive               *bool
	Search                 *string
	OrderBy                string
	OrderDir               string
	OffsetValue            int64
	LimitValue             int64
}

type ListUsersByRoleParams struct {
	RoleId      uuid.UUID
	OffsetValue int64
	LimitValue  int64
}

type RestoreRoleParams struct {
	UpdatedBy *uuid.UUID
	RoleId    uuid.UUID
}

type SoftDeleteRoleParams struct {
	DeletedBy *uuid.UUID
	RoleId    uuid.UUID
}

type UpdateRoleParams struct {
	Name        *string
	Description *string
	IsActive    *bool
	UpdatedBy   *uuid.UUID
	RoleId      uuid.UUID
}

type AddRolePermissionsParams struct {
	RoleId       uuid.UUID
	PermissionId uuid.UUID
}

type CountRolePermissionsByCodesParams struct {
	RoleId uuid.UUID
	Codes  []string
}

type DeleteRolePermissionsByPermissionIdParams struct {
	PermissionId uuid.UUID
}

type DeleteRolePermissionsByRoleIdParams struct {
	RoleId uuid.UUID
}

type ListPermissionCodesByRoleIdParams struct {
	RoleId uuid.UUID
}

type ListPermissionsByRoleIdParams struct {
	RoleId uuid.UUID
}
