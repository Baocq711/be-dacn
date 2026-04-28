package v1

import productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"

//go:generate go run github.com/jmattheis/goverter/cmd/goverter gen ./

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
type HandlerMapper interface {
	// goverter:autoMap Form
	ToUploadImagesInput(*UploadImagesRequest) *UploadImagesInput
	// goverter:autoMap Body
	ToDeleteImagesInput(*DeleteImagesRequest) *DeleteImagesInput

	ToUploadImagesResponse(*UploadImagesResult) *UploadImagesResponse

	imageToResponse(*Image) *ImageResponse
}

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
type ClientMapper interface {
	ToUploadImagesRequest(*UploadImagesInput) *productv1.UploadImagesRequest
	ToDeleteImagesRequest(*DeleteImagesInput) *productv1.DeleteImagesRequest

	ToUploadImagesResult(*productv1.UploadImagesResponse) *UploadImagesResult

	imageFileToProto(*ImageFile) *productv1.UploadImagesRequest_ImageFile
	imageResponseToResult(*productv1.UploadImagesResponse_Image) *Image
}
