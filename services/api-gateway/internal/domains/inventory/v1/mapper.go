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
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/inventory/v1:StockMovementTypeProtoToString
type HandlerMapper interface {
	// goverter:autoMap Body
	ToCheckStockInput(*CheckStockRequest) *CheckStockInput
	// goverter:autoMap Uri
	ToGetStockInfoInput(*GetStockInfoRequest) *GetStockInfoInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToUpdateStockInput(*UpdateStockRequest) *UpdateStockInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToSetLowStockThresholdInput(*SetLowStockThresholdRequest) *SetLowStockThresholdInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToSetAllowPreOrderInput(*SetAllowPreOrderRequest) *SetAllowPreOrderInput
	// goverter:autoMap Query
	ToListLowStockVariantsInput(*ListLowStockVariantsRequest) *ListLowStockVariantsInput
	// goverter:autoMap Uri
	// goverter:autoMap Query
	ToGetStockMovementsInput(*GetStockMovementsRequest) *GetStockMovementsInput
	// goverter:autoMap Body
	ToReserveStockInput(*ReserveStockRequest) *ReserveStockInput
	// goverter:autoMap Body
	ToReleaseStockInput(*ReleaseStockRequest) *ReleaseStockInput
	// goverter:autoMap Body
	ToDeductStockInput(*DeductStockRequest) *DeductStockInput
	// goverter:autoMap Body
	ToReturnStockInput(*ReturnStockRequest) *ReturnStockInput

	ToCheckStockResponse(*CheckStockResult) *CheckStockResponse
	ToGetStockInfoResponse(*GetStockInfoResult) *GetStockInfoResponse
	ToUpdateStockResponse(*UpdateStockResult) *UpdateStockResponse
	ToSetLowStockThresholdResponse(*SetLowStockThresholdResult) *SetLowStockThresholdResponse
	ToSetAllowPreOrderResponse(*SetAllowPreOrderResult) *SetAllowPreOrderResponse
	ToListLowStockVariantsResponse(*ListLowStockVariantsResult) *ListLowStockVariantsResponse
	ToGetStockMovementsResponse(*GetStockMovementsResult) *GetStockMovementsResponse

	checkStockItemBodyToInput(*CheckStockItemBody) *CheckStockItemInput
	stockMutationItemBodyToInput(*StockMutationItemBody) *StockMutationItemInput
	checkStockResultItemToResponse(*CheckStockResultItem) *CheckStockResultItemResponse
	stockInfoToResponse(*StockInfo) *StockInfoResponse
	stockMovementToResponse(*StockMovement) *StockMovementResponse
}

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationResponse
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/inventory/v1:StockMovementTypeProtoToString
type ClientMapper interface {
	ToCheckStockRequest(*CheckStockInput) *productv1.CheckStockRequest
	ToGetStockInfoRequest(*GetStockInfoInput) *productv1.GetStockInfoRequest
	ToUpdateStockRequest(*UpdateStockInput) *productv1.UpdateStockRequest
	ToSetLowStockThresholdRequest(*SetLowStockThresholdInput) *productv1.SetLowStockThresholdRequest
	ToSetAllowPreOrderRequest(*SetAllowPreOrderInput) *productv1.SetAllowPreOrderRequest
	ToListLowStockVariantsRequest(*ListLowStockVariantsInput) *productv1.ListLowStockVariantsRequest
	ToGetStockMovementsRequest(*GetStockMovementsInput) *productv1.GetStockMovementsRequest
	ToReserveStockRequest(*ReserveStockInput) *productv1.ReserveStockRequest
	ToReleaseStockRequest(*ReleaseStockInput) *productv1.ReleaseStockRequest
	ToDeductStockRequest(*DeductStockInput) *productv1.DeductStockRequest
	ToReturnStockRequest(*ReturnStockInput) *productv1.ReturnStockRequest

	ToCheckStockResult(*productv1.CheckStockResponse) *CheckStockResult
	ToGetStockInfoResult(*productv1.GetStockInfoResponse) *GetStockInfoResult
	ToUpdateStockResult(*productv1.UpdateStockResponse) *UpdateStockResult
	ToSetLowStockThresholdResult(*productv1.SetLowStockThresholdResponse) *SetLowStockThresholdResult
	ToSetAllowPreOrderResult(*productv1.SetAllowPreOrderResponse) *SetAllowPreOrderResult
	ToListLowStockVariantsResult(*productv1.ListLowStockVariantsResponse) *ListLowStockVariantsResult
	ToGetStockMovementsResult(*productv1.GetStockMovementsResponse) *GetStockMovementsResult

	checkStockItemInputToProto(*CheckStockItemInput) *productv1.CheckStockItem
	stockMutationItemInputToProto(*StockMutationItemInput) *productv1.StockMutationItem
	checkStockResultItemToResult(*productv1.CheckStockResultItem) *CheckStockResultItem
	stockInfoToResult(*productv1.StockInfo) *StockInfo
	stockMovementToResult(*productv1.StockMovement) *StockMovement
}
