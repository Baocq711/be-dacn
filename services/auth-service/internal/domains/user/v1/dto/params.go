package dto

import (
	"time"

	authEnum "github.com/Baocq711/be-dacn/auth-service/internal/domains/auth/v1/enum"
	userEnum "github.com/Baocq711/be-dacn/auth-service/internal/domains/user/v1/enum"
	"github.com/google/uuid"
)

type CheckUserExistsByEmailParams struct {
	Email    string
	Provider authEnum.AuthProvider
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
	Gender      *userEnum.Gender
	UserId      uuid.UUID
}

type ListUsersParams struct {
	Search *string
	RoleId *uuid.UUID
	Limit  int64
	Offset int64
}

type CountUsersParams struct {
	Search *string
	RoleId *uuid.UUID
}

type AdminUpdateUserByIdParams struct {
	UserId        uuid.UUID
	Name          *string
	Phone         *string
	DateOfBirth   *time.Time
	Gender        *userEnum.Gender
	EmailVerified *bool
	PhoneVerified *bool
}

type SoftDeleteUserParams struct {
	UserId uuid.UUID
}

type AdminCreateUserParams struct {
	Email         string
	RoleId        uuid.UUID
	Name          *string
	Phone         *string
	DateOfBirth   *time.Time
	Gender        *userEnum.Gender
	EmailVerified *bool
	PhoneVerified *bool
}

type GetRoleNameCodeByIdParams struct {
	RoleId uuid.UUID
}
