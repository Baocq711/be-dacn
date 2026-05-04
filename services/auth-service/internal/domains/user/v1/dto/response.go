package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/auth-service/internal/domains/user/v1/enum"
	uuid "github.com/google/uuid"
)

type GetMeResponse struct {
	User *UserResponse
}

type UpdateMeResponse struct {
	User *UserResponse
}

type UploadAvatarResponse struct {
	AvatarUrl string
}

type GetMyPermissionsResponse struct {
	Permissions []string
}

type UserResponse struct {
	UserId        uuid.UUID
	Email         string
	Name          *string
	Phone         *string
	Avatar        *string
	DateOfBirth   *time.Time
	Gender        *enum.Gender
	EmailVerified bool
	PhoneVerified bool
	CreatedAt     *time.Time
	UpdatedAt     *time.Time
}
