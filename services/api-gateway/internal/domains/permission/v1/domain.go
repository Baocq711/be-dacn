package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type ListPermissionsInput struct {
	*dto.PaginationRequest
	Resource *string
	Action   *string
	Code     *string
	IsActive *bool
}

type ListPermissionsResult struct {
	Permissions        []*Permission
	PaginationResponse *dto.PaginationResponse
}

type CreatePermissionInput struct {
	Resource    string
	Action      string
	Name        string
	Description *string
	IsActive    bool
}

type CreatePermissionResult struct {
	Permission *Permission
}

type GetPermissionByIdInput struct {
	PermissionId string
}

type GetPermissionByIdResult struct {
	Permission *Permission
}

type UpdatePermissionInput struct {
	PermissionId string
	Name         *string
	Description  *string
	IsActive     *bool
}

type UpdatePermissionResult struct {
	Permission *Permission
}

type SoftDeletePermissionInput struct {
	PermissionId string
}

type RestorePermissionInput struct {
	PermissionId string
}

type RestorePermissionResult struct {
	Permission *Permission
}

type Permission struct {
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
