package dto

import (
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
)

type ListPermissionsRequest struct {
	PaginationRequest *dto.PaginationRequest `field:"pagination"`
	Resource          *string                `field:"resource" validate:"omitempty,max=50" mod:"trim,lcase"`
	Action            *string                `field:"action" validate:"omitempty,max=50" mod:"trim,lcase"`
	Code              *string                `field:"code" validate:"omitempty,max=120" mod:"trim,lcase"`
	IsActive          *bool                  `field:"isActive" validate:"omitempty"`
}

type CreatePermissionRequest struct {
	Resource    string  `field:"resource" validate:"required,max=50" mod:"trim,lcase"`
	Action      string  `field:"action" validate:"required,max=50" mod:"trim,lcase"`
	Name        string  `field:"name" validate:"required,min=1,max=100" mod:"trim"`
	Description *string `field:"description" validate:"omitempty,max=255" mod:"trim"`
	IsActive    bool    `field:"isActive" validate:"omitempty"`
}

type GetPermissionByIdRequest struct {
	PermissionId string `field:"permissionId" validate:"required,uuidv7" mod:"trim"`
}

type UpdatePermissionRequest struct {
	PermissionId string  `field:"permissionId" validate:"required,uuidv7" mod:"trim"`
	Name         *string `field:"name" validate:"omitempty,min=1,max=100" mod:"trim"`
	Description  *string `field:"description" validate:"omitempty,max=255" mod:"trim"`
	IsActive     *bool   `field:"isActive" validate:"omitempty"`
}

type SoftDeletePermissionRequest struct {
	PermissionId string `field:"permissionId" validate:"required,uuidv7" mod:"trim"`
}

type RestorePermissionRequest struct {
	PermissionId string `field:"permissionId" validate:"required,uuidv7" mod:"trim"`
}

type GetPermissionsByCodesRequest struct {
	Codes []string `field:"codes" validate:"required,min=1,dive,required" mod:"dive,trim,lcase"`
}
