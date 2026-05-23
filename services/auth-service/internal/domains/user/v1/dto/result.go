package dto

import (
	"time"

	userEnum "github.com/Baocq711/be-dacn/auth-service/internal/domains/user/v1/enum"
	"github.com/google/uuid"
)

type CreateUserResult struct {
	UserId uuid.UUID
	RoleId uuid.UUID
}

type Role struct {
	RoleId uuid.UUID
	Code   string
	Name   string
}

type GetUserByIdResult struct {
	UserId        uuid.UUID
	Email         string
	Name          *string
	Phone         *string
	Avatar        *string
	DateOfBirth   *time.Time
	Gender        *userEnum.Gender
	EmailVerified bool
	PhoneVerified bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type UpdateUserByIdResult struct {
	UserId        uuid.UUID
	Email         string
	Name          *string
	Phone         *string
	Avatar        *string
	DateOfBirth   *time.Time
	Gender        *userEnum.Gender
	EmailVerified bool
	PhoneVerified bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type AdminUserResult struct {
	UserId        uuid.UUID
	Email         string
	Name          *string
	Phone         *string
	Avatar        *string
	DateOfBirth   *time.Time
	Gender        *userEnum.Gender
	EmailVerified bool
	PhoneVerified bool
	RoleId        uuid.UUID
	RoleName      string
	RoleCode      string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type AdminUpdateUserByIdResult struct {
	UserId        uuid.UUID
	Email         string
	Name          *string
	Phone         *string
	Avatar        *string
	DateOfBirth   *time.Time
	Gender        *userEnum.Gender
	EmailVerified bool
	PhoneVerified bool
	RoleId        uuid.UUID
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type AdminCreateUserResult struct {
	UserId        uuid.UUID
	Email         string
	Name          *string
	Phone         *string
	Avatar        *string
	DateOfBirth   *time.Time
	Gender        *userEnum.Gender
	EmailVerified bool
	PhoneVerified bool
	RoleId        uuid.UUID
	RoleCode      string
	RoleName      string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
