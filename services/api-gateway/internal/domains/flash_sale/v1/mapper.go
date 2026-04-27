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
	ToListFlashSalesInput(*ListFlashSalesQuery) *ListFlashSalesInput
	ToCreateFlashSaleInput(*CreateFlashSaleRequest) *CreateFlashSaleInput
	ToGetFlashSaleByIdInput(*GetFlashSaleByIdUri) *GetFlashSaleByIdInput

	// goverter:autoMap Request
	ToUpdateFlashSaleInput(*UpdateFlashSaleMapperRequest) *UpdateFlashSaleInput

	ToDeleteFlashSaleInput(*DeleteFlashSaleUri) *DeleteFlashSaleInput

	ToGetActiveFlashSalesResponse(*GetActiveFlashSalesResult) *GetActiveFlashSalesResponse
	ToListFlashSalesResponse(*ListFlashSalesResult) *ListFlashSalesResponse
	ToCreateFlashSaleResponse(*CreateFlashSaleResult) *CreateFlashSaleResponse
	ToGetFlashSaleByIdResponse(*GetFlashSaleByIdResult) *GetFlashSaleByIdResponse
	ToUpdateFlashSaleResponse(*UpdateFlashSaleResult) *UpdateFlashSaleResponse

	flashSaleToResponse(*FlashSale) *FlashSaleResponse
	flashSaleItemToResponse(*FlashSaleItem) *FlashSaleItemResponse
	createFlashSaleItemRequestToInput(*CreateFlashSaleItemRequest) *CreateFlashSaleItemInput
	updateFlashSaleItemRequestToInput(*UpdateFlashSaleItemRequest) *UpdateFlashSaleItemInput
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
