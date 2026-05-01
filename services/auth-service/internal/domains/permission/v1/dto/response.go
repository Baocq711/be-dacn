package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
)

type ListPermissionsResponse struct {
	Permissions        []*PermissionResponse
	PaginationResponse *dto.PaginationResponse
}

type CreatePermissionResponse struct {
	Permission *PermissionResponse
}

type GetPermissionByIdResponse struct {
	Permission *PermissionResponse
}

type UpdatePermissionResponse struct {
	Permission *PermissionResponse
}

type RestorePermissionResponse struct {
	Permission *PermissionResponse
}

type GetPermissionsByCodesResponse struct {
	Permissions []*PermissionResponse
}

type PermissionResponse struct {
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
	CreatedBy    *string
	UpdatedBy    *string
	DeletedBy    *string
}
