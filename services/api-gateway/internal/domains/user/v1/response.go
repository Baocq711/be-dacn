package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type GetMeResponse struct {
	User *UserResponse `json:"user"`
}

type GetMyPermissionsResponse struct {
	Permissions []string `json:"permissions"`
}

type UpdateMeResponse struct {
	User *UserResponse `json:"user"`
}

type UploadAvatarResponse struct {
	AvatarUrl string `json:"avatarUrl"`
}

type RoleResponse struct {
	RoleId string `json:"roleId"`
	Code   string `json:"code"`
	Name   string `json:"name"`
}

type UserResponse struct {
	UserId        string        `json:"userId"`
	Email         string        `json:"email"`
	Name          *string       `json:"name,omitempty"`
	Phone         *string       `json:"phone,omitempty"`
	Avatar        *string       `json:"avatar,omitempty"`
	DateOfBirth   *time.Time    `json:"dateOfBirth,omitempty"`
	Gender        *string       `json:"gender,omitempty"`
	EmailVerified bool          `json:"emailVerified"`
	PhoneVerified bool          `json:"phoneVerified"`
	Role          *RoleResponse `json:"role,omitempty"`
	CreatedAt     *time.Time    `json:"createdAt,omitempty"`
	UpdatedAt     *time.Time    `json:"updatedAt,omitempty"`
}

type ListUsersResponse struct {
	Users              []*UserResponse         `json:"users"`
	PaginationResponse *dto.PaginationResponse `json:"pagination"`
}

type AdminGetUserByIdResponse struct {
	User *UserResponse `json:"user"`
}

type AdminUpdateUserByIdResponse struct {
	User *UserResponse `json:"user"`
}

type AdminCreateUserResponse struct {
	User *UserResponse `json:"user"`
}
