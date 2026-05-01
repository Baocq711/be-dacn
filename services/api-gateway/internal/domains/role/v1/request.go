package v1

import "github.com/Baocq711/be-dacn/shared/pkg/http/dto"

type ListRolesQuery struct {
	*dto.PaginationRequest
	Code                   *string `form:"code" validate:"omitempty,max=100" mod:"trim,upper"`
	IsActive               *bool   `form:"isActive" validate:"omitempty"`
	IncludePermissionCount *bool   `form:"includePermissionCount" validate:"omitempty"`
}

type ListRolesRequest struct {
	Query ListRolesQuery
}

type CreateRoleBody struct {
	Code          string   `json:"code" validate:"required,max=100" mod:"trim,upper"`
	Name          string   `json:"name" validate:"required,min=1,max=255" mod:"trim"`
	Description   *string  `json:"description,omitempty" validate:"omitempty,max=500" mod:"trim"`
	IsActive      bool     `json:"isActive"`
	PermissionIds []string `json:"permissionIds" validate:"omitempty,dive,uuidv7"`
}

type CreateRoleRequest struct {
	Body CreateRoleBody
}

type RoleIdUri struct {
	RoleId string `uri:"roleId" validate:"required,uuidv7" mod:"trim"`
}

type GetRoleByIdQuery struct {
	IncludePermissions *bool `form:"includePermissions" validate:"omitempty"`
}

type GetRoleByIdRequest struct {
	Uri   RoleIdUri
	Query GetRoleByIdQuery
}

type UpdateRoleBody struct {
	Name        *string `json:"name,omitempty" validate:"omitempty,min=1,max=255" mod:"trim"`
	Description *string `json:"description,omitempty" validate:"omitempty,max=500" mod:"trim"`
	IsActive    *bool   `json:"isActive,omitempty" validate:"omitempty"`
}

type UpdateRoleRequest struct {
	Uri  RoleIdUri
	Body UpdateRoleBody
}

type SoftDeleteRoleRequest struct {
	Uri RoleIdUri
}

type RestoreRoleRequest struct {
	Uri RoleIdUri
}

type ReplaceRolePermissionsBody struct {
	PermissionIds []string `json:"permissionIds" validate:"required,dive,uuidv7"`
}

type ReplaceRolePermissionsRequest struct {
	Uri  RoleIdUri
	Body ReplaceRolePermissionsBody
}

type ListUsersByRoleQuery struct {
	*dto.PaginationRequest
}

type ListUsersByRoleRequest struct {
	Uri   RoleIdUri
	Query ListUsersByRoleQuery
}

type AssignUserRoleUri struct {
	UserId string `uri:"userId" validate:"required,uuidv7" mod:"trim"`
}

type AssignUserRoleBody struct {
	RoleId string `json:"roleId" validate:"required,uuidv7" mod:"trim"`
}

type AssignUserRoleRequest struct {
	Uri  AssignUserRoleUri
	Body AssignUserRoleBody
}
