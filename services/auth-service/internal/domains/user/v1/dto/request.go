package dto

import (
	"time"
)

type UpdateMeRequest struct {
	Name        *string    `field:"name" validate:"omitempty" mod:"trim"`
	Phone       *string    `field:"phone" validate:"omitempty,e164" mod:"trim"`
	DateOfBirth *time.Time `field:"dateOfBirth" validate:"omitempty"`
	Gender      *string    `field:"gender" validate:"omitempty,oneof=male female other" mod:"trim"`
}

type UploadAvatarRequest struct {
	Avatar   []byte `field:"avatar" validate:"required"`
	FileName string `field:"fileName" validate:"required" mod:"trim"`
}
