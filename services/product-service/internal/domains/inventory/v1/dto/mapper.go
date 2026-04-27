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
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToUUID
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:UUIDToString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
// goverter:extend StockMovementTypeToProto
// goverter:extend ProtoToStockMovementType
type HandlerMapper interface {
	ToCheckStockRequest(*productv1.CheckStockRequest) *CheckStockRequest
	ToReserveStockRequest(*productv1.ReserveStockRequest) *ReserveStockRequest
	ToReleaseStockRequest(*productv1.ReleaseStockRequest) *ReleaseStockRequest
	ToDeductStockRequest(*productv1.DeductStockRequest) *DeductStockRequest
	ToReturnStockRequest(*productv1.ReturnStockRequest) *ReturnStockRequest
	ToGetStockInfoRequest(*productv1.GetStockInfoRequest) *GetStockInfoRequest
	ToUpdateStockRequest(*productv1.UpdateStockRequest) *UpdateStockRequest
	ToSetLowStockThresholdRequest(*productv1.SetLowStockThresholdRequest) *SetLowStockThresholdRequest
	ToSetAllowPreOrderRequest(*productv1.SetAllowPreOrderRequest) *SetAllowPreOrderRequest
	ToListLowStockVariantsRequest(*productv1.ListLowStockVariantsRequest) *ListLowStockVariantsRequest
	ToGetStockMovementsRequest(*productv1.GetStockMovementsRequest) *GetStockMovementsRequest

	ToCheckStockInput(*CheckStockRequest) *CheckStockInput
	ToReserveStockInput(*ReserveStockRequest) *ReserveStockInput
	ToReleaseStockInput(*ReleaseStockRequest) *ReleaseStockInput
	ToDeductStockInput(*DeductStockRequest) *DeductStockInput
	ToReturnStockInput(*ReturnStockRequest) *ReturnStockInput
	ToGetStockInfoInput(*GetStockInfoRequest) *GetStockInfoInput
	ToUpdateStockInput(*UpdateStockRequest) *UpdateStockInput
	ToSetLowStockThresholdInput(*SetLowStockThresholdRequest) *SetLowStockThresholdInput
	ToSetAllowPreOrderInput(*SetAllowPreOrderRequest) *SetAllowPreOrderInput
	ToListLowStockVariantsInput(*ListLowStockVariantsRequest) *ListLowStockVariantsInput
	ToGetStockMovementsInput(*GetStockMovementsRequest) *GetStockMovementsInput

	ToCheckStockProtoResponse(*CheckStockResponse) *productv1.CheckStockResponse
	ToGetStockInfoProtoResponse(*GetStockInfoResponse) *productv1.GetStockInfoResponse
	ToUpdateStockProtoResponse(*UpdateStockResponse) *productv1.UpdateStockResponse
	ToSetLowStockThresholdProtoResponse(*SetLowStockThresholdResponse) *productv1.SetLowStockThresholdResponse
	ToSetAllowPreOrderProtoResponse(*SetAllowPreOrderResponse) *productv1.SetAllowPreOrderResponse
	ToListLowStockVariantsProtoResponse(*ListLowStockVariantsResponse) *productv1.ListLowStockVariantsResponse
	ToGetStockMovementsProtoResponse(*GetStockMovementsResponse) *productv1.GetStockMovementsResponse
}

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTimestamp
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
// goverter:extend StockMovementTypeFromDB
// goverter:extend StockMovementTypeToDB
type RepositoryMapper interface {
	ToReserveStockParams(*ReserveStockParams) *sqlc.ReserveStockParams
	ToReleaseStockParams(*ReleaseStockParams) *sqlc.ReleaseStockParams
	ToDeductStockParams(*DeductStockParams) *sqlc.DeductStockParams
	ToReturnStockParams(*ReturnStockParams) *sqlc.ReturnStockParams
	ToGetVariantStockInfoParams(*GetVariantStockInfoParams) *sqlc.GetVariantStockInfoParams
	ToUpdateVariantStockParams(*UpdateVariantStockParams) *sqlc.UpdateVariantStockParams
	ToSetLowStockThresholdParams(*SetLowStockThresholdParams) *sqlc.SetLowStockThresholdParams
	ToSetAllowPreOrderParams(*SetAllowPreOrderParams) *sqlc.SetAllowPreOrderParams
	ToListLowStockVariantsParams(*ListLowStockVariantsParams) *sqlc.ListLowStockVariantsParams
	ToInsertStockMovementParams(*InsertStockMovementParams) *sqlc.InsertStockMovementParams
	ToListStockMovementsByVariantIdParams(*ListStockMovementsByVariantIdParams) *sqlc.ListStockMovementsByVariantIdParams
	ToCountStockMovementsByVariantIdParams(*CountStockMovementsByVariantIdParams) *sqlc.CountStockMovementsByVariantIdParams

	ToStockMutationResult(*sqlc.ReserveStockRow) *StockMutationResult
	ToReleaseStockResult(*sqlc.ReleaseStockRow) *StockMutationResult
	ToDeductStockResult(*sqlc.DeductStockRow) *StockMutationResult
	ToReturnStockResult(*sqlc.ReturnStockRow) *StockMutationResult
	ToGetVariantStockInfoResult(*sqlc.GetVariantStockInfoRow) *GetVariantStockInfoResult
	ToUpdateVariantStockResult(*sqlc.UpdateVariantStockRow) *UpdateVariantStockResult
	ToSetLowStockThresholdResult(*sqlc.SetLowStockThresholdRow) *SetLowStockThresholdResult
	ToSetAllowPreOrderResult(*sqlc.SetAllowPreOrderRow) *SetAllowPreOrderResult
	ToListLowStockVariantsResult([]*sqlc.ListLowStockVariantsRow) []*ListLowStockVariantsResult
	ToInsertStockMovementResult(*sqlc.InsertStockMovementRow) *InsertStockMovementResult
	ToListStockMovementsByVariantIdResult([]*sqlc.ListStockMovementsByVariantIdRow) []*ListStockMovementsByVariantIdResult
}
