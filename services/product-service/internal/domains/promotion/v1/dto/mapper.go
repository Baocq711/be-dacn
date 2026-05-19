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
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:MapStringStringToBytes
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:BytesToMapStringString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringSliceToBytes
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:BytesToStringSlice
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
// goverter:extend ProtoToEnumDiscountType
// goverter:extend EnumToProtoDiscountType
// goverter:extend ProtoToEnumPromotionTargetType
// goverter:extend EnumToProtoPromotionTargetType
type HandlerMapper interface {
	ToCreatePromotionRequest(*productv1.CreatePromotionRequest) *CreatePromotionRequest
	ToUpdatePromotionRequest(*productv1.UpdatePromotionRequest) *UpdatePromotionRequest
	ToGetPromotionByIdRequest(*productv1.GetPromotionByIdRequest) *GetPromotionByIdRequest
	ToListPromotionsRequest(*productv1.ListPromotionsRequest) *ListPromotionsRequest
	ToDeletePromotionRequest(*productv1.DeletePromotionRequest) *DeletePromotionRequest
	ToGetPromotionUsageStatsRequest(*productv1.GetPromotionUsageStatsRequest) *GetPromotionUsageStatsRequest
	ToGetActivePromotionsRequest(*productv1.GetActivePromotionsRequest) *GetActivePromotionsRequest
	ToValidatePromotionRequest(*productv1.ValidatePromotionRequest) *ValidatePromotionRequest
	ToRecordPromotionUsageRequest(*productv1.RecordPromotionUsageRequest) *RecordPromotionUsageRequest

	ToCreatePromotionInput(*CreatePromotionRequest) *CreatePromotionInput
	ToUpdatePromotionInput(*UpdatePromotionRequest) *UpdatePromotionInput
	ToGetPromotionByIdInput(*GetPromotionByIdRequest) *GetPromotionByIdInput
	ToListPromotionsInput(*ListPromotionsRequest) *ListPromotionsInput
	ToDeletePromotionInput(*DeletePromotionRequest) *DeletePromotionInput
	ToGetPromotionUsageStatsInput(*GetPromotionUsageStatsRequest) *GetPromotionUsageStatsInput
	ToGetActivePromotionsInput(*GetActivePromotionsRequest) *GetActivePromotionsInput
	ToValidatePromotionInput(*ValidatePromotionRequest) *ValidatePromotionInput
	ToRecordPromotionUsageInput(*RecordPromotionUsageRequest) *RecordPromotionUsageInput

	ToCreatePromotionResponse(*CreatePromotionResponse) *productv1.CreatePromotionResponse
	ToUpdatePromotionResponse(*UpdatePromotionResponse) *productv1.UpdatePromotionResponse
	ToGetPromotionByIdResponse(*GetPromotionByIdResponse) *productv1.GetPromotionByIdResponse
	ToListPromotionsResponse(*ListPromotionsResponse) *productv1.ListPromotionsResponse
	ToGetActivePromotionsResponse(*GetActivePromotionsResponse) *productv1.GetActivePromotionsResponse
	ToValidatePromotionResponse(*ValidatePromotionResponse) *productv1.ValidatePromotionResponse
	// ToRecordPromotionUsageResponse(*RecordPromotionUsageResponse) *productv1.RecordPromotionUsageResponse
	ToGetPromotionUsageStatsResponse(*GetPromotionUsageStatsResponse) *productv1.GetPromotionUsageStatsResponse
}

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
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:MapStringStringToBytes
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:BytesToMapStringString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringSliceToBytes
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:BytesToStringSlice
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
type RepositoryMapper interface {
	ToCreatePromotionParams(*CreatePromotionParams) *sqlc.CreatePromotionParams
	ToGetPromotionByIdParams(*GetPromotionByIdParams) *sqlc.GetPromotionByIdParams
	ToGetPromotionByCouponCodeParams(*GetPromotionByCouponCodeParams) *sqlc.GetPromotionByCouponCodeParams
	ToListPromotionsParams(*ListPromotionsParams) *sqlc.ListPromotionsParams
	ToCountPromotionsParams(*CountPromotionsParams) *sqlc.CountPromotionsParams
	ToUpdatePromotionParams(*UpdatePromotionParams) *sqlc.UpdatePromotionParams
	ToDeletePromotionParams(*DeletePromotionParams) *sqlc.DeletePromotionParams
	ToCheckPromotionExistsParams(*CheckPromotionExistsParams) *sqlc.CheckPromotionExistsParams
	ToGetActivePromotionsByProductIdParams(*GetActivePromotionsByProductIdParams) *sqlc.GetActivePromotionsByProductIdParams
	ToIncrementPromotionUsageCountParams(*IncrementPromotionUsageCountParams) *sqlc.IncrementPromotionUsageCountParams
	ToAddPromotionProductParams(*AddPromotionProductParams) *sqlc.AddPromotionProductParams
	ToRemovePromotionProductsParams(*RemovePromotionProductsParams) *sqlc.RemovePromotionProductsParams
	ToListProductIdsByPromotionIdParams(*ListProductIdsByPromotionIdParams) *sqlc.ListProductIdsByPromotionIdParams
	ToCheckPromotionAppliesToProductParams(*CheckPromotionAppliesToProductParams) *sqlc.CheckPromotionAppliesToProductParams
	ToCreatePromotionUsageParams(*CreatePromotionUsageParams) *sqlc.CreatePromotionUsageParams
	ToReservePromotionUsageParams(*ReservePromotionUsageParams) *sqlc.ReservePromotionUsageParams
	ToGetPromotionUsageStatsParams(*GetPromotionUsageStatsParams) *sqlc.GetPromotionUsageStatsParams
	ToListRecentPromotionUsagesParams(*ListRecentPromotionUsagesParams) *sqlc.ListRecentPromotionUsagesParams
	ToCountUserPromotionUsagesParams(*CountUserPromotionUsagesParams) *sqlc.CountUserPromotionUsagesParams
	ToAddPromotionCategoryParams(*AddPromotionCategoryParams) *sqlc.AddPromotionCategoryParams
	ToRemovePromotionCategoriesParams(*RemovePromotionCategoriesParams) *sqlc.RemovePromotionCategoriesParams
	ToListCategoryIdsByPromotionIdParams(*ListCategoryIdsByPromotionIdParams) *sqlc.ListCategoryIdsByPromotionIdParams
	ToCheckPromotionAppliesToCategoryParams(*CheckPromotionAppliesToCategoryParams) *sqlc.CheckPromotionAppliesToCategoryParams

	ToCreatePromotionResult(*sqlc.CreatePromotionRow) *CreatePromotionResult
	ToGetPromotionByIdResult(*sqlc.GetPromotionByIdRow) *GetPromotionByIdResult
	ToGetPromotionByCouponCodeResult(*sqlc.GetPromotionByCouponCodeRow) *GetPromotionByCouponCodeResult
	ToListPromotionsResult([]*sqlc.ListPromotionsRow) []*ListPromotionsResult
	ToUpdatePromotionResult(*sqlc.UpdatePromotionRow) *UpdatePromotionResult
	ToGetActivePromotionsResult([]*sqlc.GetActivePromotionsRow) []*GetActivePromotionsResult
	ToGetActivePromotionsByProductIdResult([]*sqlc.GetActivePromotionsByProductIdRow) []*GetActivePromotionsByProductIdResult
	ToCreatePromotionUsageResult(*sqlc.CreatePromotionUsageRow) *CreatePromotionUsageResult
	ToGetPromotionUsageStatsResult(*sqlc.GetPromotionUsageStatsRow) *GetPromotionUsageStatsResult
	ToListRecentPromotionUsagesResult([]*sqlc.ListRecentPromotionUsagesRow) []*ListRecentPromotionUsagesResult
}
