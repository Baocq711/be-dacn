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

type UpdateUserAvatarResult struct {
	AvatarUrl *string
}
