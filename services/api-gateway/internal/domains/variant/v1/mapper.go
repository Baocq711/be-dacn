package v1

import productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"

//go:generate go run github.com/jmattheis/goverter/cmd/goverter gen ./

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationResponse
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
type HandlerMapper interface {
	// goverter:autoMap Uri
	// goverter:autoMap Query
	ToListVariantsByProductIdInput(*ListVariantsByProductIdRequest) *ListVariantsByProductIdInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToCreateVariantByProductIdInput(*CreateVariantByProductIdRequest) *CreateVariantInput
	// goverter:autoMap Body
	ToCreateVariantInput(*CreateVariantRequest) *CreateVariantInput
	// goverter:autoMap Uri
	ToGetVariantByIdInput(*GetVariantByIdRequest) *GetVariantByIdInput
	// goverter:autoMap Uri
	ToGetVariantBySkuInput(*GetVariantBySkuRequest) *GetVariantBySkuInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToUpdateVariantInput(*UpdateVariantRequest) *UpdateVariantInput
	// goverter:autoMap Uri
	ToDeleteVariantInput(*DeleteVariantRequest) *DeleteVariantInput

	ToListVariantsByProductIdResponse(*ListVariantsByProductIdResult) *ListVariantsByProductIdResponse
	ToCreateVariantResponse(*CreateVariantResult) *CreateVariantResponse
	ToGetVariantByIdResponse(*GetVariantByIdResult) *GetVariantByIdResponse
	ToGetVariantBySkuResponse(*GetVariantBySkuResult) *GetVariantBySkuResponse
	ToUpdateVariantResponse(*UpdateVariantResult) *UpdateVariantResponse

	variantToResponse(*Variant) *VariantResponse
}

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationResponse
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
type ClientMapper interface {
	ToListVariantsByProductIdRequest(*ListVariantsByProductIdInput) *productv1.ListVariantsByProductIdRequest
	ToCreateVariantRequest(*CreateVariantInput) *productv1.CreateVariantRequest
	ToGetVariantByIdRequest(*GetVariantByIdInput) *productv1.GetVariantByIdRequest
	ToGetVariantBySkuRequest(*GetVariantBySkuInput) *productv1.GetVariantBySkuRequest
	ToUpdateVariantRequest(*UpdateVariantInput) *productv1.UpdateVariantRequest
	ToDeleteVariantRequest(*DeleteVariantInput) *productv1.DeleteVariantRequest

	ToListVariantsByProductIdResult(*productv1.ListVariantsByProductIdResponse) *ListVariantsByProductIdResult
	ToCreateVariantResult(*productv1.CreateVariantResponse) *CreateVariantResult
	ToGetVariantByIdResult(*productv1.GetVariantByIdResponse) *GetVariantByIdResult
	ToGetVariantBySkuResult(*productv1.GetVariantBySkuResponse) *GetVariantBySkuResult
	ToUpdateVariantResult(*productv1.UpdateVariantResponse) *UpdateVariantResult

	variantResponseToResult(*productv1.Variant) *Variant
}
