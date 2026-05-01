package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type ListPermissionsResponse struct {
	Permissions        []*PermissionResponse   `json:"permissions"`
	PaginationResponse *dto.PaginationResponse `json:"pagination"`
}

type CreatePermissionResponse struct {
	Permission *PermissionResponse `json:"permission"`
}

type GetPermissionByIdResponse struct {
	Permission *PermissionResponse `json:"permission"`
}

type UpdatePermissionResponse struct {
	Permission *PermissionResponse `json:"permission"`
}

type RestorePermissionResponse struct {
	Permission *PermissionResponse `json:"permission"`
}

type PermissionResponse struct {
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
