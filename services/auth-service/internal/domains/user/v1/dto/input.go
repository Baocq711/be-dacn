package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/auth-service/internal/domains/user/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	uuid "github.com/google/uuid"
)

type UpdateMeInput struct {
	Name        *string
	Phone       *string
	DateOfBirth *time.Time
	Gender      *enum.Gender
}

type UploadAvatarInput struct {
	Avatar   []byte
	FileName string
}

type ListUsersInput struct {
	Pagination *dto.PaginationRequest
	Search     *string
	RoleId     *uuid.UUID
}

type AdminGetUserByIdInput struct {
	UserId uuid.UUID
}

type AdminUpdateUserByIdInput struct {
	UserId        uuid.UUID
	Name          *string
	Phone         *string
	DateOfBirth   *time.Time
	Gender        *enum.Gender
	EmailVerified *bool
	PhoneVerified *bool
}

type DeleteUserInput struct {
	UserId uuid.UUID
}

type AdminCreateUserInput struct {
	Email         string
	Password      string
	RoleId        uuid.UUID
	Name          *string
	Phone         *string
	DateOfBirth   *time.Time
	Gender        *enum.Gender
	EmailVerified *bool
	PhoneVerified *bool
}
