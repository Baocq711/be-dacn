package dto

type UploadImagesInput struct {
	Files  []*ImageFileInput
	Folder string
}

type ImageFileInput struct {
	Data        []byte
	FileName    string
	ContentType string
}

type DeleteImagesInput struct {
	ObjectKeys []string
}
