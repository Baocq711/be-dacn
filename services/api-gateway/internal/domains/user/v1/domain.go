package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/api-gateway/internal/domains/user/v1/enum"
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
	CreatedAt     *time.Time
	UpdatedAt     *time.Time
}
