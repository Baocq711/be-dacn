package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/auth-service/internal/domains/auth/v1/enum"
	"github.com/google/uuid"
)

type CreateAuthParams struct {
	UserId       uuid.UUID
	PasswordHash *string
	Provider     enum.AuthProvider
}

type CreateOtpParams struct {
	Email     string
	Otp       string
	Type      enum.OtpType
	ExpiresAt time.Time
}

type CreateRefreshTokenParams struct {
	AuthId    uuid.UUID
	ExpiresAt time.Time
}

type DeleteAllByAuthIdParams struct {
	AuthId uuid.UUID
}

type DeleteOtpByEmailAndTypeParams struct {
	Email string
	Type  enum.OtpType
}

type DeleteOtpByIdParams struct {
	OtpId uuid.UUID
}

type DeleteRefreshTokenByIdParams struct {
	RefreshTokenId uuid.UUID
}

type FindRefreshTokenByIdParams struct {
	Id uuid.UUID
}

type GetAuthByEmailParams struct {
	Email    string
	Provider enum.AuthProvider
}

type GetAuthByIdParams struct {
	Id uuid.UUID
}

type GetOtpByEmailAndTypeParams struct {
	Email string
	Type  enum.OtpType
}

type GetPasswordHashByUserIdParams struct {
	UserId uuid.UUID
}

type UpdateFailedAttemptsOtpByIdParams struct {
	OtpId uuid.UUID
}

type UpdatePasswordHashParams struct {
	PasswordHash *string
	AuthId       uuid.UUID
}

type GetAuthByProviderIdParams struct {
	Provider   enum.AuthProvider
	ProviderId *string
}

type CreateAuthForExistingUserParams struct {
	UserId               uuid.UUID
	Provider             enum.AuthProvider
	ProviderId           *string
	ProviderRefreshToken *string
}

type UpdateProviderRefreshTokenByIdParams struct {
	ProviderRefreshToken *string
	AuthId               uuid.UUID
}

type GetUserIdByEmailParams struct {
	Email string
}
