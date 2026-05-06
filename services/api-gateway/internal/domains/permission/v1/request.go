package v1

import "github.com/Baocq711/be-dacn/shared/pkg/http/dto"

type ListPermissionsQuery struct {
	*dto.PaginationRequest
	Resource *string `form:"resource" validate:"omitempty,max=100" mod:"trim,lcase"`
	Action   *string `form:"action" validate:"omitempty,max=100" mod:"trim,lcase"`
	Code     *string `form:"code" validate:"omitempty,max=200" mod:"trim,lcase"`
	IsActive *bool   `form:"isActive" validate:"omitempty"`
}

type ListPermissionsRequest struct {
	Query ListPermissionsQuery
}

type CreatePermissionBody struct {
	Resource    string  `json:"resource" validate:"required,max=100" mod:"trim,lcase"`
	Action      string  `json:"action" validate:"required,max=100" mod:"trim,lcase"`
	Name        string  `json:"name" validate:"required,min=1,max=255" mod:"trim"`
	Description *string `json:"description,omitempty" validate:"omitempty,max=500" mod:"trim"`
	IsActive    bool    `json:"isActive"`
}

type CreatePermissionRequest struct {
	Body CreatePermissionBody
}

type PermissionIdUri struct {
	PermissionId string `uri:"permissionId" validate:"required,uuidv7" mod:"trim"`
}

type GetPermissionByIdRequest struct {
	Uri PermissionIdUri
}

type UpdatePermissionBody struct {
	Name        *string `json:"name,omitempty" validate:"omitempty,min=1,max=255" mod:"trim"`
	Description *string `json:"description,omitempty" validate:"omitempty,max=500" mod:"trim"`
	IsActive    *bool   `json:"isActive,omitempty" validate:"omitempty"`
}

type UpdatePermissionRequest struct {
	Uri  PermissionIdUri
	Body UpdatePermissionBody
}

type SoftDeletePermissionRequest struct {
	Uri PermissionIdUri
}

type RestorePermissionRequest struct {
	Uri PermissionIdUri
}
