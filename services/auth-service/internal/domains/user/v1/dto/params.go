package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/auth-service/internal/domains/auth/v1/enum"
	"github.com/google/uuid"
)

type CheckUserExistsByEmailParams struct {
	Email    string
	Provider enum.AuthProvider
}

type CreateUserParams struct {
	Email  string
	Name   *string
	RoleId uuid.UUID
}

type GetUserByIdParams struct {
	UserId uuid.UUID
}

type UpdateUserAvatarParams struct {
	Avatar *string
	UserId uuid.UUID
}

type UpdateUserByIdParams struct {
	Name        *string
	Phone       *string
	DateOfBirth *time.Time
	Gender      *string
	UserId      uuid.UUID
}
