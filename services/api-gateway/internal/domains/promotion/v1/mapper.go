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
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/promotion/v1:DiscountTypeStringToProto
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/promotion/v1:DiscountTypeProtoToString
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/promotion/v1:PromotionTargetTypeStringToProto
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/promotion/v1:PromotionTargetTypeStringPtrToProtoPtr
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/promotion/v1:PromotionTargetTypeProtoToString
type HandlerMapper interface {
	// goverter:autoMap Query
	ToGetActivePromotionsInput(*GetActivePromotionsRequest) *GetActivePromotionsInput
	// goverter:autoMap Body
	ToValidatePromotionInput(*ValidatePromotionRequest) *ValidatePromotionInput
	// goverter:autoMap Query
	ToListPromotionsInput(*ListPromotionsRequest) *ListPromotionsInput
	// goverter:autoMap Body
	ToCreatePromotionInput(*CreatePromotionRequest) *CreatePromotionInput
	// goverter:autoMap Uri
	ToGetPromotionByIdInput(*GetPromotionByIdRequest) *GetPromotionByIdInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToUpdatePromotionInput(*UpdatePromotionRequest) *UpdatePromotionInput
	// goverter:autoMap Uri
	ToDeletePromotionInput(*DeletePromotionRequest) *DeletePromotionInput
	// goverter:autoMap Uri
	ToGetPromotionUsageStatsInput(*GetPromotionUsageStatsRequest) *GetPromotionUsageStatsInput

	ToGetActivePromotionsResponse(*GetActivePromotionsResult) *GetActivePromotionsResponse
	ToValidatePromotionResponse(*ValidatePromotionResult) *ValidatePromotionResponse
	ToListPromotionsResponse(*ListPromotionsResult) *ListPromotionsResponse
	ToCreatePromotionResponse(*CreatePromotionResult) *CreatePromotionResponse
	ToGetPromotionByIdResponse(*GetPromotionByIdResult) *GetPromotionByIdResponse
	ToUpdatePromotionResponse(*UpdatePromotionResult) *UpdatePromotionResponse
	ToGetPromotionUsageStatsResponse(*GetPromotionUsageStatsResult) *GetPromotionUsageStatsResponse

	validatePromotionItemBodyToInput(*ValidatePromotionItemBody) *ValidatePromotionItemInput

	promotionToResponse(*Promotion) *PromotionResponse

	promotionUsageItemToResponse(*PromotionUsageItem) *PromotionUsageItemResponse
}

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationResponse
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTimestamp
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/promotion/v1:DiscountTypeStringToProto
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/promotion/v1:DiscountTypeProtoToString
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/promotion/v1:PromotionTargetTypeStringToProto
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/promotion/v1:PromotionTargetTypeStringPtrToProtoPtr
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/promotion/v1:PromotionTargetTypeProtoToString
type ClientMapper interface {
	ToGetActivePromotionsRequest(*GetActivePromotionsInput) *productv1.GetActivePromotionsRequest
	ToValidatePromotionRequest(*ValidatePromotionInput) *productv1.ValidatePromotionRequest
	ToListPromotionsRequest(*ListPromotionsInput) *productv1.ListPromotionsRequest
	ToCreatePromotionRequest(*CreatePromotionInput) *productv1.CreatePromotionRequest
	ToGetPromotionByIdRequest(*GetPromotionByIdInput) *productv1.GetPromotionByIdRequest
	ToUpdatePromotionRequest(*UpdatePromotionInput) *productv1.UpdatePromotionRequest
	ToDeletePromotionRequest(*DeletePromotionInput) *productv1.DeletePromotionRequest
	ToGetPromotionUsageStatsRequest(*GetPromotionUsageStatsInput) *productv1.GetPromotionUsageStatsRequest

	ToGetActivePromotionsResult(*productv1.GetActivePromotionsResponse) *GetActivePromotionsResult
	ToValidatePromotionResult(*productv1.ValidatePromotionResponse) *ValidatePromotionResult
	ToListPromotionsResult(*productv1.ListPromotionsResponse) *ListPromotionsResult
	ToCreatePromotionResult(*productv1.CreatePromotionResponse) *CreatePromotionResult
	ToGetPromotionByIdResult(*productv1.GetPromotionByIdResponse) *GetPromotionByIdResult
	ToUpdatePromotionResult(*productv1.UpdatePromotionResponse) *UpdatePromotionResult
	ToGetPromotionUsageStatsResult(*productv1.GetPromotionUsageStatsResponse) *GetPromotionUsageStatsResult

	validatePromotionItemInputToProto(*ValidatePromotionItemInput) *productv1.ValidatePromotionRequest_OrderItem
	promotionResponseToResult(*productv1.Promotion) *Promotion
	promotionUsageItemResponseToResult(*productv1.PromotionUsageItem) *PromotionUsageItem
}
