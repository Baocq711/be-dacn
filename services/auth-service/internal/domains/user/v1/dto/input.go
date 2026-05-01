package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/auth-service/internal/domains/user/v1/enum"
)

type UpdateMeInput struct {
	Name        *string
	Phone       *string
	DateOfBirth *time.Time
	Gender      *enum.Gender
}

type UploadAvatarInput struct {
	Avatar   []byte
	FileName string
}
