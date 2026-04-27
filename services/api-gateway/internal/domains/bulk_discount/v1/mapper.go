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
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/bulk_discount/v1:DiscountTypeStringToProto
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/bulk_discount/v1:DiscountTypeProtoToString
type HandlerMapper interface {
	ToGetBulkDiscountTiersForProductInput(*GetBulkDiscountTiersForProductUri) *GetBulkDiscountTiersForProductInput
	ToListBulkDiscountTiersInput(*ListBulkDiscountTiersQuery) *ListBulkDiscountTiersInput
	ToCreateBulkDiscountTierInput(*CreateBulkDiscountTierRequest) *CreateBulkDiscountTierInput
	ToGetBulkDiscountTierByIdInput(*GetBulkDiscountTierByIdUri) *GetBulkDiscountTierByIdInput
	// goverter:autoMap Request
	ToUpdateBulkDiscountTierInput(*UpdateBulkDiscountTierMapperRequest) *UpdateBulkDiscountTierInput
	ToDeleteBulkDiscountTierInput(*DeleteBulkDiscountTierUri) *DeleteBulkDiscountTierInput

	ToGetBulkDiscountTiersForProductResponse(*GetBulkDiscountTiersForProductResult) *GetBulkDiscountTiersForProductResponse
	ToListBulkDiscountTiersResponse(*ListBulkDiscountTiersResult) *ListBulkDiscountTiersResponse
	ToCreateBulkDiscountTierResponse(*CreateBulkDiscountTierResult) *CreateBulkDiscountTierResponse
	ToGetBulkDiscountTierByIdResponse(*GetBulkDiscountTierByIdResult) *GetBulkDiscountTierByIdResponse
	ToUpdateBulkDiscountTierResponse(*UpdateBulkDiscountTierResult) *UpdateBulkDiscountTierResponse

	bulkDiscountTierToResponse(*BulkDiscountTier) *BulkDiscountTierResponse
}

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationResponse
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/bulk_discount/v1:DiscountTypeStringToProto
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/bulk_discount/v1:DiscountTypeProtoToString
type ClientMapper interface {
	ToGetBulkDiscountTiersForProductRequest(*GetBulkDiscountTiersForProductInput) *productv1.GetBulkDiscountTiersForProductRequest
	ToListBulkDiscountTiersRequest(*ListBulkDiscountTiersInput) *productv1.ListBulkDiscountTiersRequest
	ToCreateBulkDiscountTierRequest(*CreateBulkDiscountTierInput) *productv1.CreateBulkDiscountTierRequest
	ToGetBulkDiscountTierByIdRequest(*GetBulkDiscountTierByIdInput) *productv1.GetBulkDiscountTierByIdRequest
	ToUpdateBulkDiscountTierRequest(*UpdateBulkDiscountTierInput) *productv1.UpdateBulkDiscountTierRequest
	ToDeleteBulkDiscountTierRequest(*DeleteBulkDiscountTierInput) *productv1.DeleteBulkDiscountTierRequest

	ToGetBulkDiscountTiersForProductResult(*productv1.GetBulkDiscountTiersForProductResponse) *GetBulkDiscountTiersForProductResult
	ToListBulkDiscountTiersResult(*productv1.ListBulkDiscountTiersResponse) *ListBulkDiscountTiersResult
	ToCreateBulkDiscountTierResult(*productv1.CreateBulkDiscountTierResponse) *CreateBulkDiscountTierResult
	ToGetBulkDiscountTierByIdResult(*productv1.GetBulkDiscountTierByIdResponse) *GetBulkDiscountTierByIdResult
	ToUpdateBulkDiscountTierResult(*productv1.UpdateBulkDiscountTierResponse) *UpdateBulkDiscountTierResult

	bulkDiscountTierResponseToResult(*productv1.BulkDiscountTier) *BulkDiscountTier
}
