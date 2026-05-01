package dto

import (
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type ListPermissionsInput struct {
	PaginationRequest *dto.PaginationRequest
	Resource          *string
	Action            *string
	Code              *string
	IsActive          *bool
}

type CreatePermissionInput struct {
	Resource    string
	Action      string
	Name        string
	Description *string
	IsActive    bool
}

type GetPermissionByIdInput struct {
	PermissionId uuid.UUID
}

type UpdatePermissionInput struct {
	PermissionId uuid.UUID
	Name         *string
	Description  *string
	IsActive     *bool
}

type SoftDeletePermissionInput struct {
	PermissionId uuid.UUID
}

type RestorePermissionInput struct {
	PermissionId uuid.UUID
}

type GetPermissionsByCodesInput struct {
	Codes []string
}
