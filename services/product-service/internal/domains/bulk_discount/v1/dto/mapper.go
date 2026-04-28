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
// goverter:extend github.com/Baocq711/be-dacn/product-service/internal/domains/promotion/v1/dto:ProtoToEnumDiscountType
// goverter:extend github.com/Baocq711/be-dacn/product-service/internal/domains/promotion/v1/dto:EnumToProtoDiscountType
// goverter:extend ProtoToEnumBulkDiscountTargetType
// goverter:extend EnumToProtoBulkDiscountTargetType
type HandlerMapper interface {
	ToCreateBulkDiscountTierRequest(*productv1.CreateBulkDiscountTierRequest) *CreateBulkDiscountTierRequest
	ToUpdateBulkDiscountTierRequest(*productv1.UpdateBulkDiscountTierRequest) *UpdateBulkDiscountTierRequest
	ToGetBulkDiscountTierByIdRequest(*productv1.GetBulkDiscountTierByIdRequest) *GetBulkDiscountTierByIdRequest
	ToListBulkDiscountTiersRequest(*productv1.ListBulkDiscountTiersRequest) *ListBulkDiscountTiersRequest
	ToDeleteBulkDiscountTierRequest(*productv1.DeleteBulkDiscountTierRequest) *DeleteBulkDiscountTierRequest
	ToGetBulkDiscountTiersForProductRequest(*productv1.GetBulkDiscountTiersForProductRequest) *GetBulkDiscountTiersForProductRequest
	ToCalculateBulkDiscountRequest(*productv1.CalculateBulkDiscountRequest) *CalculateBulkDiscountRequest

	ToCreateBulkDiscountTierInput(*CreateBulkDiscountTierRequest) *CreateBulkDiscountTierInput
	ToUpdateBulkDiscountTierInput(*UpdateBulkDiscountTierRequest) *UpdateBulkDiscountTierInput
	ToGetBulkDiscountTierByIdInput(*GetBulkDiscountTierByIdRequest) *GetBulkDiscountTierByIdInput
	ToListBulkDiscountTiersInput(*ListBulkDiscountTiersRequest) *ListBulkDiscountTiersInput
	ToDeleteBulkDiscountTierInput(*DeleteBulkDiscountTierRequest) *DeleteBulkDiscountTierInput
	ToGetBulkDiscountTiersForProductInput(*GetBulkDiscountTiersForProductRequest) *GetBulkDiscountTiersForProductInput
	ToCalculateBulkDiscountInput(*CalculateBulkDiscountRequest) *CalculateBulkDiscountInput

	ToCreateBulkDiscountTierResponse(*CreateBulkDiscountTierResponse) *productv1.CreateBulkDiscountTierResponse
	ToUpdateBulkDiscountTierResponse(*UpdateBulkDiscountTierResponse) *productv1.UpdateBulkDiscountTierResponse
	ToGetBulkDiscountTierByIdResponse(*GetBulkDiscountTierByIdResponse) *productv1.GetBulkDiscountTierByIdResponse
	ToListBulkDiscountTiersResponse(*ListBulkDiscountTiersResponse) *productv1.ListBulkDiscountTiersResponse
	ToGetBulkDiscountTiersForProductResponse(*GetBulkDiscountTiersForProductResponse) *productv1.GetBulkDiscountTiersForProductResponse
	ToCalculateBulkDiscountResponse(*CalculateBulkDiscountResponse) *productv1.CalculateBulkDiscountResponse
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
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
type RepositoryMapper interface {
	ToCreateBulkDiscountTierParams(*CreateBulkDiscountTierParams) *sqlc.CreateBulkDiscountTierParams
	ToGetBulkDiscountTierByIdParams(*GetBulkDiscountTierByIdParams) *sqlc.GetBulkDiscountTierByIdParams
	ToListBulkDiscountTiersParams(*ListBulkDiscountTiersParams) *sqlc.ListBulkDiscountTiersParams
	ToCountBulkDiscountTiersParams(*CountBulkDiscountTiersParams) *sqlc.CountBulkDiscountTiersParams
	ToUpdateBulkDiscountTierParams(*UpdateBulkDiscountTierParams) *sqlc.UpdateBulkDiscountTierParams
	ToDeleteBulkDiscountTierParams(*DeleteBulkDiscountTierParams) *sqlc.DeleteBulkDiscountTierParams
	ToGetBulkDiscountTiersForProductParams(*GetBulkDiscountTiersForProductParams) *sqlc.GetBulkDiscountTiersForProductParams
	ToGetBestBulkDiscountForProductParams(*GetBestBulkDiscountForProductParams) *sqlc.GetBestBulkDiscountForProductParams

	ToCreateBulkDiscountTierResult(*sqlc.CreateBulkDiscountTierRow) *CreateBulkDiscountTierResult
	ToGetBulkDiscountTierByIdResult(*sqlc.GetBulkDiscountTierByIdRow) *GetBulkDiscountTierByIdResult
	ToListBulkDiscountTiersResult([]*sqlc.ListBulkDiscountTiersRow) []*ListBulkDiscountTiersResult
	ToUpdateBulkDiscountTierResult(*sqlc.UpdateBulkDiscountTierRow) *UpdateBulkDiscountTierResult
	ToGetBulkDiscountTiersForProductResult([]*sqlc.GetBulkDiscountTiersForProductRow) []*GetBulkDiscountTiersForProductResult
	ToGetBestBulkDiscountForProductResult(*sqlc.GetBestBulkDiscountForProductRow) *GetBestBulkDiscountForProductResult
}
