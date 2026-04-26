package v1

import "time"

type GetMeResult struct {
	User *User
}

type UpdateMeInput struct {
	Name        *string
	Phone       *string
	DateOfBirth *time.Time
	Gender      *string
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
	Gender        *string
	EmailVerified bool
	PhoneVerified bool
	CreatedAt     *time.Time
	UpdatedAt     *time.Time
}
