package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/auth-service/internal/domains/auth/v1/enum"
	"github.com/google/uuid"
)

type CreateAuthResult struct {
	AuthId uuid.UUID
}

type CreateRefreshTokenResult struct {
	RefreshTokenId uuid.UUID
	ExpiresAt      time.Time
}

type DeleteRefreshTokenByIdResult struct {
	UserId uuid.UUID
	AuthId uuid.UUID
	RoleId uuid.UUID
}

type FindRefreshTokenByIdResult struct {
	RefreshTokenId uuid.UUID
	UserId         uuid.UUID
}

type GetAuthByEmailResult struct {
	AuthId       uuid.UUID
	UserId       uuid.UUID
	Email        string
	PasswordHash *string
	Provider     enum.AuthProvider
	RoleId       uuid.UUID
}

type GetAuthByIdResult struct {
	AuthId uuid.UUID
	UserId uuid.UUID
}

type GetOtpByEmailAndTypeResult struct {
	OtpId     uuid.UUID
	Otp       string
	ExpiresAt time.Time
}

type GetPasswordHashByUserIdResult struct {
	AuthId       uuid.UUID
	PasswordHash *string
}

type GetAuthByProviderIdResult struct {
	AuthId uuid.UUID
	UserId uuid.UUID
	Email  string
	RoleId uuid.UUID
}

type CreateAuthForExistingUserResult struct {
	AuthId uuid.UUID
}

type GetUserIdByEmailResult struct {
	UserId uuid.UUID
	RoleId uuid.UUID
}
