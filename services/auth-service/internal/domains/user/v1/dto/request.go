package dto

import (
	"time"
)

type UpdateMeRequest struct {
	Name        *string    `validate:"omitempty" mod:"trim"`
	Phone       *string    `validate:"omitempty,e164" mod:"trim"`
	DateOfBirth *time.Time `validate:"omitempty"`
	Gender      *string    `validate:"omitempty,oneof=male female other" mod:"trim"`
}

type UploadAvatarRequest struct {
	Avatar   []byte `validate:"required"`
	FileName string `validate:"required" mod:"trim"`
}
