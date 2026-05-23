package v1

import "github.com/Baocq711/be-dacn/shared/pkg/http/dto"

type UpdateMeBody struct {
	Name        *string `json:"name,omitempty" validate:"omitempty,min=1"`
	Phone       *string `json:"phone,omitempty" validate:"omitempty,e164"`
	DateOfBirth *string `json:"dateOfBirth,omitempty" validate:"omitempty,min=1"`
	Gender      *string `json:"gender,omitempty" validate:"omitempty,min=1"`
}

type UpdateMeRequest struct {
	Body UpdateMeBody
}

type UploadAvatarForm struct {
	Avatar   []byte `validate:"required,min=1"`
	FileName string `validate:"required,min=1"`
}

type UploadAvatarRequest struct {
	Form UploadAvatarForm
}

type ListUsersQuery struct {
	*dto.PaginationRequest
	RoleId *string `form:"roleId" validate:"omitempty,uuid"`
}

type ListUsersRequest struct {
	Query ListUsersQuery
}

type GetUserByIdUri struct {
	UserId string `uri:"userId" validate:"required,uuid"`
}

type AdminGetUserByIdRequest struct {
	Uri GetUserByIdUri
}

type AdminUpdateUserBody struct {
	Name          *string `json:"name,omitempty" validate:"omitempty,min=1"`
	Phone         *string `json:"phone,omitempty" validate:"omitempty,e164"`
	DateOfBirth   *string `json:"dateOfBirth,omitempty" validate:"omitempty"`
	Gender        *string `json:"gender,omitempty" validate:"omitempty"`
	EmailVerified *bool   `json:"emailVerified,omitempty"`
	PhoneVerified *bool   `json:"phoneVerified,omitempty"`
}

type AdminUpdateUserByIdRequest struct {
	Uri  GetUserByIdUri
	Body AdminUpdateUserBody
}

type DeleteUserByIdUri struct {
	UserId string `uri:"userId" validate:"required,uuid"`
}

type DeleteUserByIdRequest struct {
	Uri DeleteUserByIdUri
}

type AdminCreateUserBody struct {
	Email         string  `json:"email" validate:"required,email"`
	Password      string  `json:"password" validate:"required,min=8"`
	RoleId        string  `json:"roleId" validate:"required,uuid"`
	Name          *string `json:"name,omitempty" validate:"omitempty,min=1"`
	Phone         *string `json:"phone,omitempty" validate:"omitempty,e164"`
	DateOfBirth   *string `json:"dateOfBirth,omitempty" validate:"omitempty"`
	Gender        *string `json:"gender,omitempty" validate:"omitempty"`
	EmailVerified *bool   `json:"emailVerified,omitempty"`
	PhoneVerified *bool   `json:"phoneVerified,omitempty"`
}

type AdminCreateUserRequest struct {
	Body AdminCreateUserBody
}
