package dto

import (
	"github.com/Baocq711/be-dacn/product-service/generated/sqlc"
	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
)

//go:generate go run github.com/jmattheis/goverter/cmd/goverter gen ./

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/grpc/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/grpc/dto:ToPaginationResponse
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTimestamp
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimePtrToTimestampPtr
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToUUID
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:UUIDToString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:MapStringStringToBytes
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:BytesToMapStringString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringSliceToBytes
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:BytesToStringSlice
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
// goverter:extend ProtoToEnumFlashSaleStatus
// goverter:extend EnumToProtoFlashSaleStatus
type HandlerMapper interface {
	ToCreateFlashSaleRequest(*productv1.CreateFlashSaleRequest) *CreateFlashSaleRequest
	ToUpdateFlashSaleRequest(*productv1.UpdateFlashSaleRequest) *UpdateFlashSaleRequest
	ToGetFlashSaleByIdRequest(*productv1.GetFlashSaleByIdRequest) *GetFlashSaleByIdRequest
	ToListFlashSalesRequest(*productv1.ListFlashSalesRequest) *ListFlashSalesRequest
	ToDeleteFlashSaleRequest(*productv1.DeleteFlashSaleRequest) *DeleteFlashSaleRequest
	ToGetFlashSalePricesRequest(*productv1.GetFlashSalePricesRequest) *GetFlashSalePricesRequest
	ToIncrementFlashSaleItemSoldCountRequest(*productv1.IncrementFlashSaleItemSoldCountRequest) *IncrementFlashSaleItemSoldCountRequest

	ToCreateFlashSaleInput(*CreateFlashSaleRequest) *CreateFlashSaleInput
	ToUpdateFlashSaleInput(*UpdateFlashSaleRequest) *UpdateFlashSaleInput
	ToGetFlashSaleByIdInput(*GetFlashSaleByIdRequest) *GetFlashSaleByIdInput
	ToListFlashSalesInput(*ListFlashSalesRequest) *ListFlashSalesInput
	ToDeleteFlashSaleInput(*DeleteFlashSaleRequest) *DeleteFlashSaleInput
	ToGetFlashSalePricesInput(*GetFlashSalePricesRequest) *GetFlashSalePricesInput
	ToIncrementFlashSaleItemSoldCountInput(*IncrementFlashSaleItemSoldCountRequest) *IncrementFlashSaleItemSoldCountInput

	ToCreateFlashSaleResponse(*CreateFlashSaleResponse) *productv1.CreateFlashSaleResponse
	ToUpdateFlashSaleResponse(*UpdateFlashSaleResponse) *productv1.UpdateFlashSaleResponse
	ToGetFlashSaleByIdResponse(*GetFlashSaleByIdResponse) *productv1.GetFlashSaleByIdResponse
	ToListFlashSalesResponse(*ListFlashSalesResponse) *productv1.ListFlashSalesResponse
	ToGetActiveFlashSalesResponse(*GetActiveFlashSalesResponse) *productv1.GetActiveFlashSalesResponse
	ToGetFlashSalePricesResponse(*GetFlashSalePricesResponse) *productv1.GetFlashSalePricesResponse
}

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/grpc/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/grpc/dto:ToPaginationResponse
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTimestamp
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimePtrToTimestampPtr
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToUUID
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:UUIDToString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:MapStringStringToBytes
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:BytesToMapStringString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringSliceToBytes
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:BytesToStringSlice
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
type RepositoryMapper interface {
	ToCreateFlashSaleParams(*CreateFlashSaleParams) *sqlc.CreateFlashSaleParams
	ToGetFlashSaleByIdParams(*GetFlashSaleByIdParams) *sqlc.GetFlashSaleByIdParams
	ToListFlashSalesParams(*ListFlashSalesParams) *sqlc.ListFlashSalesParams
	ToCountFlashSalesParams(*CountFlashSalesParams) *sqlc.CountFlashSalesParams
	ToUpdateFlashSaleParams(*UpdateFlashSaleParams) *sqlc.UpdateFlashSaleParams
	ToDeleteFlashSaleParams(*DeleteFlashSaleParams) *sqlc.DeleteFlashSaleParams
	ToAddFlashSaleItemParams(*AddFlashSaleItemParams) *sqlc.AddFlashSaleItemParams
	ToRemoveFlashSaleItemsParams(*RemoveFlashSaleItemsParams) *sqlc.RemoveFlashSaleItemsParams
	ToListFlashSaleItemsByFlashSaleIdParams(*ListFlashSaleItemsByFlashSaleIdParams) *sqlc.ListFlashSaleItemsByFlashSaleIdParams
	ToIncrementFlashSaleItemSoldCountParams(*IncrementFlashSaleItemSoldCountParams) *sqlc.IncrementFlashSaleItemSoldCountParams

	ToCreateFlashSaleResult(*sqlc.CreateFlashSaleRow) *CreateFlashSaleResult
	ToGetFlashSaleByIdResult(*sqlc.GetFlashSaleByIdRow) *GetFlashSaleByIdResult
	ToListFlashSalesResult([]*sqlc.ListFlashSalesRow) []*ListFlashSalesResult
	ToUpdateFlashSaleResult(*sqlc.UpdateFlashSaleRow) *UpdateFlashSaleResult
	ToGetActiveFlashSalesResult([]*sqlc.GetActiveFlashSalesRow) []*GetActiveFlashSalesResult
	ToAddFlashSaleItemResult(*sqlc.AddFlashSaleItemRow) *AddFlashSaleItemResult
	ToListFlashSaleItemsByFlashSaleIdResult([]*sqlc.ListFlashSaleItemsByFlashSaleIdRow) []*ListFlashSaleItemsByFlashSaleIdResult
	ToGetFlashSalePricesByVariantIdsResult([]*sqlc.GetFlashSalePricesByVariantIdsRow) []*GetFlashSalePricesByVariantIdsResult
}
