package dto

import (
	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
)

//go:generate go run github.com/jmattheis/goverter/cmd/goverter gen ./

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
type HandlerMapper interface {
	ToUploadImagesRequest(*productv1.UploadImagesRequest) *UploadImagesRequest
	ToDeleteImagesRequest(*productv1.DeleteImagesRequest) *DeleteImagesRequest

	ToUploadImagesInput(*UploadImagesRequest) *UploadImagesInput
	ToDeleteImagesInput(*DeleteImagesRequest) *DeleteImagesInput

	ToUploadImagesResponse(*UploadImagesResponse) *productv1.UploadImagesResponse
}
