package v1

type UploadImagesResponse struct {
	Images []*ImageResponse `json:"images"`
}

type ImageResponse struct {
	Url       string `json:"url"`
	ObjectKey string `json:"objectKey"`
}
