package dto

type UploadImagesRequest struct {
	Files  []*ImageFile `field:"files" validate:"required,min=1,max=10,dive"`
	Folder string       `field:"folder" validate:"required,oneof=products variants reviews" mod:"trim"`
}

type ImageFile struct {
	Data        []byte `field:"data" validate:"required,min=1"`
	FileName    string `field:"fileName" validate:"required,min=1" mod:"trim"`
	ContentType string `field:"contentType" validate:"omitempty,oneof=image/jpeg image/png image/webp image/gif" mod:"trim"`
}

type DeleteImagesRequest struct {
	ObjectKeys []string `field:"objectKeys" validate:"required,min=1,dive,required" mod:"dive,trim"`
}
