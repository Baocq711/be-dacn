package dto

import (
	"time"

	"github.com/google/uuid"
)

type CreateUserResult struct {
	UserId uuid.UUID
	RoleId uuid.UUID
}

type GetUserByIdResult struct {
	User *User
}

type UpdateUserByIdResult struct {
	User *User
}

type UpdateUserAvatarResult struct {
	AvatarUrl *string
}

type User struct {
	UserId        uuid.UUID
	Email         string
	Name          *string
	Phone         *string
	Avatar        *string
	DateOfBirth   *time.Time
	Gender        *string
	EmailVerified bool
	PhoneVerified bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
