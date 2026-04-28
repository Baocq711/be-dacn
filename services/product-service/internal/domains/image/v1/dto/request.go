package dto

type UploadImagesRequest struct {
	Files  []*ImageFile `validate:"required,min=1,max=10,dive"`
	Folder string       `validate:"required,oneof=products variants" mod:"trim"`
}

type ImageFile struct {
	Data        []byte `validate:"required,min=1"`
	FileName    string `validate:"required,min=1" mod:"trim"`
	ContentType string `validate:"omitempty,oneof=image/jpeg image/png image/webp image/gif" mod:"trim"`
}

type DeleteImagesRequest struct {
	ObjectKeys []string `validate:"required,min=1,dive,required" mod:"dive,trim"`
}
