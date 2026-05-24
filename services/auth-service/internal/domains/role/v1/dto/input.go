package dto

import (
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type ListRolesInput struct {
	PaginationRequest      *dto.PaginationRequest
	Code                   *string
	IsActive               *bool
	IncludePermissionCount *bool
}

type CreateRoleInput struct {
	Code          string
	Name          string
	Description   *string
	IsActive      bool
	PermissionIds []uuid.UUID
}

type GetRoleByIdInput struct {
	RoleId             uuid.UUID
	IncludePermissions *bool
}

type UpdateRoleInput struct {
	RoleId      uuid.UUID
	Name        *string
	Description *string
	IsActive    *bool
}

type SoftDeleteRoleInput struct {
	RoleId uuid.UUID
}

type RestoreRoleInput struct {
	RoleId uuid.UUID
}

type ReplaceRolePermissionsInput struct {
	RoleId        uuid.UUID
	PermissionIds []uuid.UUID
}

type ListUsersByRoleInput struct {
	RoleId            uuid.UUID
	PaginationRequest *dto.PaginationRequest
}

type AssignUserRoleInput struct {
	UserId uuid.UUID
	RoleId uuid.UUID
}

type GetUserRoleInput struct {
	UserId uuid.UUID
}

type GetRolePermissionsInput struct {
	RoleId uuid.UUID
}

type CheckRolePermissionsInput struct {
	RoleId      uuid.UUID
	Permissions []string
}
