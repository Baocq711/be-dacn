package dto

import (
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
)

type ListRolesRequest struct {
	PaginationRequest      *dto.PaginationRequest `field:"pagination"`
	Code                   *string                `field:"code" validate:"omitempty,max=50" mod:"trim,upper"`
	IsActive               *bool                  `field:"isActive" validate:"omitempty"`
	IncludePermissionCount *bool                  `field:"includePermissionCount" validate:"omitempty"`
}

type CreateRoleRequest struct {
	Code          string   `field:"code" validate:"required,max=50" mod:"trim,upper"`
	Name          string   `field:"name" validate:"required,min=1,max=100" mod:"trim"`
	Description   *string  `field:"description" validate:"omitempty,max=255" mod:"trim"`
	IsActive      bool     `field:"isActive" validate:"omitempty"`
	PermissionIds []string `field:"permissionIds" validate:"omitempty,dive,uuidv7"`
}

type GetRoleByIdRequest struct {
	RoleId             string `field:"roleId" validate:"required,uuidv7" mod:"trim"`
	IncludePermissions *bool  `field:"includePermissions" validate:"omitempty"`
}

type UpdateRoleRequest struct {
	RoleId      string  `field:"roleId" validate:"required,uuidv7" mod:"trim"`
	Name        *string `field:"name" validate:"omitempty,min=1,max=100" mod:"trim"`
	Description *string `field:"description" validate:"omitempty,max=255" mod:"trim"`
	IsActive    *bool   `field:"isActive" validate:"omitempty"`
}

type SoftDeleteRoleRequest struct {
	RoleId string `field:"roleId" validate:"required,uuidv7" mod:"trim"`
}

type RestoreRoleRequest struct {
	RoleId string `field:"roleId" validate:"required,uuidv7" mod:"trim"`
}

type ReplaceRolePermissionsRequest struct {
	RoleId        string   `field:"roleId" validate:"required,uuidv7" mod:"trim"`
	PermissionIds []string `field:"permissionIds" validate:"omitempty,dive,uuidv7"`
}

type ListUsersByRoleRequest struct {
	RoleId            string                 `field:"roleId" validate:"required,uuidv7" mod:"trim"`
	PaginationRequest *dto.PaginationRequest `field:"pagination"`
}

type AssignUserRoleRequest struct {
	UserId string `field:"userId" validate:"required,uuidv7" mod:"trim"`
	RoleId string `field:"roleId" validate:"required,uuidv7" mod:"trim"`
}

type GetUserRoleRequest struct {
	UserId string `field:"userId" validate:"required,uuidv7" mod:"trim"`
}

type GetRolePermissionsRequest struct {
	RoleId string `field:"roleId" validate:"required,uuidv7" mod:"trim"`
}

type CheckRolePermissionsRequest struct {
	RoleId      string   `field:"roleId" validate:"required,uuidv7" mod:"trim"`
	Permissions []string `field:"permissions" validate:"required,min=1,dive,required" mod:"dive,trim,lower"`
}
