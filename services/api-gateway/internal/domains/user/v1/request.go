package v1

type UpdateMeRequest struct {
	Name        *string `json:"name,omitempty" validate:"omitempty,min=1"`
	Phone       *string `json:"phone,omitempty" validate:"omitempty,e164"`
	DateOfBirth *string `json:"dateOfBirth,omitempty" validate:"omitempty,min=1"`
	Gender      *string `json:"gender,omitempty" validate:"omitempty,min=1"`
}

type UploadAvatarRequest struct {
	Avatar   []byte `form:"avatar" validate:"required"`
	FileName string `form:"fileName" validate:"required"`
}
