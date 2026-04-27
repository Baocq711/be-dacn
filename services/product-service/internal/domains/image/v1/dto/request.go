package dto

type UploadImagesRequest struct {
	Files  []*ImageFile `validate:"required,min=1,max=10,dive"`
	Folder string       `validate:"required,oneof=products variants"`
}

type ImageFile struct {
	Data        []byte `validate:"required,min=1"`
	FileName    string `validate:"required,min=1"`
	ContentType string `validate:"omitempty"`
}

type DeleteImagesRequest struct {
	ObjectKeys []string `validate:"required,min=1,dive,required" mod:"dive,trim"`
}
