package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/api-gateway/internal/domains/user/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type GetMeResult struct {
	User *User
}

type GetMyPermissionsResult struct {
	Permissions []string
}

type UpdateMeInput struct {
	Name        *string
	Phone       *string
	DateOfBirth *time.Time
	Gender      *enum.Gender
}

type UpdateMeResult struct {
	User *User
}

type UploadAvatarInput struct {
	Avatar   []byte
	FileName string
}

type UploadAvatarResult struct {
	AvatarUrl string
}

type Role struct {
	RoleId string
	Code   string
	Name   string
}

type User struct {
	UserId        string
	Email         string
	Name          *string
	Phone         *string
	Avatar        *string
	DateOfBirth   *time.Time
	Gender        *enum.Gender
	EmailVerified bool
	PhoneVerified bool
	Role          *Role
	CreatedAt     *time.Time
	UpdatedAt     *time.Time
}

type ListUsersInput struct {
	*dto.PaginationRequest
	RoleId *string
}

type ListUsersResult struct {
	Users              []*User
	PaginationResponse *dto.PaginationResponse
}

type AdminGetUserByIdInput struct {
	UserId string
}

type AdminGetUserByIdResult struct {
	User *User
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

type AdminUpdateUserByIdResult struct {
	User *User
}

type DeleteUserByIdInput struct {
	UserId string
}

type AdminCreateUserInput struct {
	Email         string
	Password      string
	RoleId        string
	Name          *string
	Phone         *string
	DateOfBirth   *time.Time
	Gender        *enum.Gender
	EmailVerified *bool
	PhoneVerified *bool
}

type AdminCreateUserResult struct {
	User *User
}
