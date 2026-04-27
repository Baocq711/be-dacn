package v1

type UploadImagesResponse struct {
	Images []*UploadImagesResponse_Image
}

type UploadImagesResponse_Image struct {
	Url       string
	ObjectKey string
}
