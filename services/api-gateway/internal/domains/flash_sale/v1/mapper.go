package v1

import productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"

//go:generate go run github.com/jmattheis/goverter/cmd/goverter gen ./

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationResponse
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTimestamp
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/flash_sale/v1:FlashSaleStatusStringPtrToProtoPtr
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/flash_sale/v1:FlashSaleStatusProtoToString
type HandlerMapper interface {
	ToGetActiveFlashSalesInput(*GetActiveFlashSalesRequest) *GetActiveFlashSalesInput
	// goverter:autoMap Query
	ToListFlashSalesInput(*ListFlashSalesRequest) *ListFlashSalesInput
	// goverter:autoMap Body
	ToCreateFlashSaleInput(*CreateFlashSaleRequest) *CreateFlashSaleInput
	// goverter:autoMap Uri
	ToGetFlashSaleByIdInput(*GetFlashSaleByIdRequest) *GetFlashSaleByIdInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToUpdateFlashSaleInput(*UpdateFlashSaleRequest) *UpdateFlashSaleInput
	// goverter:autoMap Uri
	ToDeleteFlashSaleInput(*DeleteFlashSaleRequest) *DeleteFlashSaleInput

	ToGetActiveFlashSalesResponse(*GetActiveFlashSalesResult) *GetActiveFlashSalesResponse
	ToListFlashSalesResponse(*ListFlashSalesResult) *ListFlashSalesResponse
	ToCreateFlashSaleResponse(*CreateFlashSaleResult) *CreateFlashSaleResponse
	ToGetFlashSaleByIdResponse(*GetFlashSaleByIdResult) *GetFlashSaleByIdResponse
	ToUpdateFlashSaleResponse(*UpdateFlashSaleResult) *UpdateFlashSaleResponse

	createFlashSaleItemBodyToInput(*CreateFlashSaleItemBody) *CreateFlashSaleItemInput
	updateFlashSaleItemBodyToInput(*UpdateFlashSaleItemBody) *UpdateFlashSaleItemInput

	flashSaleToResponse(*FlashSale) *FlashSaleResponse
	flashSaleItemToResponse(*FlashSaleItem) *FlashSaleItemResponse
}

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationResponse
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTimestamp
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/flash_sale/v1:FlashSaleStatusStringPtrToProtoPtr
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/flash_sale/v1:FlashSaleStatusProtoToString
type ClientMapper interface {
	ToListFlashSalesRequest(*ListFlashSalesInput) *productv1.ListFlashSalesRequest
	ToCreateFlashSaleRequest(*CreateFlashSaleInput) *productv1.CreateFlashSaleRequest
	ToGetFlashSaleByIdRequest(*GetFlashSaleByIdInput) *productv1.GetFlashSaleByIdRequest
	ToUpdateFlashSaleRequest(*UpdateFlashSaleInput) *productv1.UpdateFlashSaleRequest
	ToDeleteFlashSaleRequest(*DeleteFlashSaleInput) *productv1.DeleteFlashSaleRequest

	ToGetActiveFlashSalesResult(*productv1.GetActiveFlashSalesResponse) *GetActiveFlashSalesResult
	ToListFlashSalesResult(*productv1.ListFlashSalesResponse) *ListFlashSalesResult
	ToCreateFlashSaleResult(*productv1.CreateFlashSaleResponse) *CreateFlashSaleResult
	ToGetFlashSaleByIdResult(*productv1.GetFlashSaleByIdResponse) *GetFlashSaleByIdResult
	ToUpdateFlashSaleResult(*productv1.UpdateFlashSaleResponse) *UpdateFlashSaleResult

	createFlashSaleItemInputToProto(*CreateFlashSaleItemInput) *productv1.CreateFlashSaleRequest_FlashSaleItem
	updateFlashSaleItemInputToProto(*UpdateFlashSaleItemInput) *productv1.UpdateFlashSaleRequest_FlashSaleItem

	flashSaleResponseToResult(*productv1.FlashSale) *FlashSale
	flashSaleItemResponseToResult(*productv1.FlashSaleItem) *FlashSaleItem
}
