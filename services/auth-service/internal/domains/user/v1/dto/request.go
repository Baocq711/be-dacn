package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/auth-service/internal/domains/user/v1/enum"
)

type UpdateMeRequest struct {
	Name        *string      `field:"name" validate:"omitempty" mod:"trim"`
	Phone       *string      `field:"phone" validate:"omitempty,e164" mod:"trim"`
	DateOfBirth *time.Time   `field:"dateOfBirth" validate:"omitempty"`
	Gender      *enum.Gender `field:"gender" validate:"omitempty,oneof=0 1 2" mod:"trim"`
}

type UploadAvatarRequest struct {
	Avatar   []byte `field:"avatar" validate:"required"`
	FileName string `field:"fileName" validate:"required" mod:"trim"`
}
