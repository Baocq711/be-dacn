package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/auth-service/internal/domains/user/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	uuid "github.com/google/uuid"
)

type GetMeResponse struct {
	User *UserResponse
}

type UpdateMeResponse struct {
	User *UserResponse
}

type UploadAvatarResponse struct {
	AvatarUrl string
}

type GetMyPermissionsResponse struct {
	Permissions []string
}

type RoleResponse struct {
	RoleId uuid.UUID
	Code   string
	Name   string
}

type UserResponse struct {
	UserId        uuid.UUID
	Email         string
	Name          *string
	Phone         *string
	Avatar        *string
	DateOfBirth   *time.Time
	Gender        *enum.Gender
	EmailVerified bool
	PhoneVerified bool
	Role          *RoleResponse
	CreatedAt     *time.Time
	UpdatedAt     *time.Time
}

type ListUsersResponse struct {
	Users      []*UserResponse
	Pagination *dto.PaginationResponse
}

type AdminGetUserByIdResponse struct {
	User *UserResponse
}

type AdminUpdateUserByIdResponse struct {
	User *UserResponse
}

type AdminCreateUserResponse struct {
	User *UserResponse
}
