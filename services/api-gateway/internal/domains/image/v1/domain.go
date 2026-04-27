package v1

type UploadImagesInput struct {
	Files  []*ImageFile
	Folder string
}

type UploadImagesResult struct {
	Images []*UploadImagesResult_Image
}

type UploadImagesResult_Image struct {
	Url       string
	ObjectKey string
}

type DeleteImagesInput struct {
	ObjectKeys []string
}
