package dto

import (
	"time"

	"github.com/google/uuid"
)

type CheckUserExistsByEmailParams struct {
	Email string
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
