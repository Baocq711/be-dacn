package v1

type UpdateMeBody struct {
	Name        *string `json:"name,omitempty" validate:"omitempty,min=1"`
	Phone       *string `json:"phone,omitempty" validate:"omitempty,e164"`
	DateOfBirth *string `json:"dateOfBirth,omitempty" validate:"omitempty,min=1"`
	Gender      *string `json:"gender,omitempty" validate:"omitempty,min=1"`
}

type UpdateMeRequest struct {
	Body UpdateMeBody
}

type UploadAvatarForm struct {
	Avatar   []byte `validate:"required,min=1"`
	FileName string `validate:"required,min=1"`
}

type UploadAvatarRequest struct {
	Form UploadAvatarForm
}
