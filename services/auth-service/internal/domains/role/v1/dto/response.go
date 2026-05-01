package dto

import (
	"time"

	authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type name struct {
	authv1.ListRolesResponse
}

type ListRolesResponse struct {
	Roles              []*Role
	PaginationResponse *dto.PaginationResponse
}

type CreateRoleResponse struct {
	RoleDetail *RoleDetail
}

type GetRoleByIdResponse struct {
	RoleDetail *RoleDetail
}

type UpdateRoleResponse struct {
	Role *Role
}

type RestoreRoleResponse struct {
	Role *Role
}

type ReplaceRolePermissionsResponse struct {
	RoleDetail *RoleDetail
}

type ListUsersByRoleResponse struct {
	Users              []*UserRoleItem
	PaginationResponse *dto.PaginationResponse
}

type AssignUserRoleResponse struct {
	User *UserRoleItem
}

type GetUserRoleResponse struct {
	UserId       uuid.UUID
	RoleId       uuid.UUID
	RoleCode     string
	RoleIsActive bool
}

type GetRolePermissionsResponse struct {
	RoleId      uuid.UUID
	Permissions []string
}

type CheckRolePermissionsResponse struct {
	Allowed            bool
	MissingPermissions []string
}

type Role struct {
	RoleId          uuid.UUID
	Code            string
	Name            string
	Description     *string
	IsSystem        bool
	IsActive        bool
	CreatedAt       *time.Time
	UpdatedAt       *time.Time
	DeletedAt       *time.Time
	CreatedBy       *string
	UpdatedBy       *string
	DeletedBy       *string
	PermissionCount int64
}

type RoleDetail struct {
	Role        *Role
	Permissions []*RolePermission
}

type UserRoleItem struct {
	UserId    uuid.UUID
	Email     string
	Name      *string
	Avatar    *string
	RoleId    uuid.UUID
	RoleCode  string
	CreatedAt *time.Time
	UpdatedAt *time.Time
}

type RolePermission struct {
	PermissionId uuid.UUID
	Code         string
	Resource     string
	Action       string
	Name         string
	Description  *string
	IsSystem     bool
	IsActive     bool
	CreatedAt    *time.Time
	UpdatedAt    *time.Time
	DeletedAt    *time.Time
}
