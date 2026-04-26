package dto

import "time"

type UpdateMeInput struct {
	Name        *string
	Phone       *string
	DateOfBirth *time.Time
	Gender      *string
}

type UploadAvatarInput struct {
	Avatar   []byte
	FileName string
}
