package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type ListRolesInput struct {
	*dto.PaginationRequest
	Code                   *string
	IsActive               *bool
	IncludePermissionCount *bool
}

type ListRolesResult struct {
	Roles              []*Role
	PaginationResponse *dto.PaginationResponse
}

type CreateRoleInput struct {
	Code          string
	Name          string
	Description   *string
	IsActive      bool
	PermissionIds []string
}

type CreateRoleResult struct {
	RoleDetail *RoleDetail
}

type GetRoleByIdInput struct {
	RoleId             string
	IncludePermissions *bool
}

type GetRoleByIdResult struct {
	RoleDetail *RoleDetail
}

type UpdateRoleInput struct {
	RoleId      string
	Name        *string
	Description *string
	IsActive    *bool
}

type UpdateRoleResult struct {
	Role *Role
}

type SoftDeleteRoleInput struct {
	RoleId string
}

type RestoreRoleInput struct {
	RoleId string
}

type RestoreRoleResult struct {
	Role *Role
}

type ReplaceRolePermissionsInput struct {
	RoleId        string
	PermissionIds []string
}

type ReplaceRolePermissionsResult struct {
	RoleDetail *RoleDetail
}

type ListUsersByRoleInput struct {
	*dto.PaginationRequest
	RoleId string
}

type ListUsersByRoleResult struct {
	Users              []*UserRoleItem
	PaginationResponse *dto.PaginationResponse
}

type AssignUserRoleInput struct {
	UserId string
	RoleId string
}

type AssignUserRoleResult struct {
	User *UserRoleItem
}

type Role struct {
	RoleId          string
	Code            string
	Name            string
	Description     *string
	IsSystem        bool
	IsActive        bool
	CreatedAt       *time.Time
	UpdatedAt       *time.Time
	DeletedAt       *time.Time
	PermissionCount int64
}

type RolePermission struct {
	PermissionId string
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

type RoleDetail struct {
	Role        *Role
	Permissions []*RolePermission
}

type UserRoleItem struct {
	UserId    string
	Email     string
	Name      *string
	Avatar    *string
	RoleId    string
	RoleCode  string
	CreatedAt *time.Time
	UpdatedAt *time.Time
}
