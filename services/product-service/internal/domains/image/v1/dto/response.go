package dto

type UploadImagesResponse struct {
	Images []*Image
}

type Image struct {
	Url       string
	ObjectKey string
}
