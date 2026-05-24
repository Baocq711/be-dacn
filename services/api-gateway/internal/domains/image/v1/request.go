package v1

type ImageFile struct {
	Data        []byte `validate:"required,min=1"`
	FileName    string `validate:"required,min=1"`
	ContentType string `validate:"omitempty"`
}

type UploadImagesForm struct {
	Files  []*ImageFile `validate:"required,min=1,max=10,dive"`
	Folder string       `validate:"required,oneof=products variants reviews"`
}

type UploadImagesRequest struct {
	Form UploadImagesForm
}

type DeleteImagesBody struct {
	ObjectKeys []string `json:"objectKeys" validate:"required,min=1,dive,required"`
}

type DeleteImagesRequest struct {
	Body DeleteImagesBody
}
