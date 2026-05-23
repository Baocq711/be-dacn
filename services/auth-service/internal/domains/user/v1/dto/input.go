package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/auth-service/internal/domains/user/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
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
	RoleId     *string
}

type AdminGetUserByIdInput struct {
	UserId string
}

type AdminUpdateUserByIdInput struct {
	UserId        string
	Name          *string
	Phone         *string
	DateOfBirth   *time.Time
	Gender        *enum.Gender
	EmailVerified *bool
	PhoneVerified *bool
}

type DeleteUserInput struct {
	UserId string
}
