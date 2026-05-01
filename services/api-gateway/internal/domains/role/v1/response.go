package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type ListRolesResponse struct {
	Roles              []*RoleResponse         `json:"roles"`
	PaginationResponse *dto.PaginationResponse `json:"pagination"`
}

type CreateRoleResponse struct {
	RoleDetail *RoleDetailResponse `json:"roleDetail"`
}

type GetRoleByIdResponse struct {
	RoleDetail *RoleDetailResponse `json:"roleDetail"`
}

type UpdateRoleResponse struct {
	Role *RoleResponse `json:"role"`
}

type RestoreRoleResponse struct {
	Role *RoleResponse `json:"role"`
}

type ReplaceRolePermissionsResponse struct {
	RoleDetail *RoleDetailResponse `json:"roleDetail"`
}

type ListUsersByRoleResponse struct {
	Users              []*UserRoleItemResponse `json:"users"`
	PaginationResponse *dto.PaginationResponse `json:"pagination"`
}

type AssignUserRoleResponse struct {
	User *UserRoleItemResponse `json:"user"`
}

type RoleResponse struct {
	RoleId          string     `json:"roleId"`
	Code            string     `json:"code"`
	Name            string     `json:"name"`
	Description     *string    `json:"description,omitempty"`
	IsSystem        bool       `json:"isSystem"`
	IsActive        bool       `json:"isActive"`
	CreatedAt       *time.Time `json:"createdAt,omitempty"`
	UpdatedAt       *time.Time `json:"updatedAt,omitempty"`
	DeletedAt       *time.Time `json:"deletedAt,omitempty"`
	PermissionCount int64      `json:"permissionCount"`
}

type RolePermissionResponse struct {
	PermissionId string     `json:"permissionId"`
	Code         string     `json:"code"`
	Resource     string     `json:"resource"`
	Action       string     `json:"action"`
	Name         string     `json:"name"`
	Description  *string    `json:"description,omitempty"`
	IsSystem     bool       `json:"isSystem"`
	IsActive     bool       `json:"isActive"`
	CreatedAt    *time.Time `json:"createdAt,omitempty"`
	UpdatedAt    *time.Time `json:"updatedAt,omitempty"`
	DeletedAt    *time.Time `json:"deletedAt,omitempty"`
}

type RoleDetailResponse struct {
	Role        *RoleResponse             `json:"role"`
	Permissions []*RolePermissionResponse `json:"permissions,omitempty"`
}

type UserRoleItemResponse struct {
	UserId    string     `json:"userId"`
	Email     string     `json:"email"`
	Name      *string    `json:"name,omitempty"`
	Avatar    *string    `json:"avatar,omitempty"`
	RoleId    string     `json:"roleId"`
	RoleCode  string     `json:"roleCode"`
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
}
