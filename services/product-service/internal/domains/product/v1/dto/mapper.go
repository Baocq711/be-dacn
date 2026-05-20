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
type HandlerMapper interface {
	ToGetAllProductRequest(*productv1.GetAllProductRequest) *GetAllProductRequest
	ToCreateProductRequest(*productv1.CreateProductRequest) *CreateProductRequest
	ToGetProductByIdRequest(*productv1.GetProductByIdRequest) *GetProductByIdRequest
	ToGetProductBySlugRequest(*productv1.GetProductBySlugRequest) *GetProductBySlugRequest
	ToUpdateProductRequest(*productv1.UpdateProductRequest) *UpdateProductRequest
	ToDeleteProductRequest(*productv1.DeleteProductRequest) *DeleteProductRequest
	ToGetProductsByIdsRequest(*productv1.GetProductsByIdsRequest) *GetProductsByIdsRequest
	ToVirtualTryOnRequest(*productv1.VirtualTryOnRequest) *VirtualTryOnRequest
	ToSearchProductsRequest(*productv1.SearchProductsRequest) *SearchProductsRequest
	ToAutocompleteProductsRequest(*productv1.AutocompleteProductsRequest) *AutocompleteProductsRequest

	ToGetAllProductInput(*GetAllProductRequest) *GetAllProductInput
	ToCreateProductInput(*CreateProductRequest) *CreateProductInput
	ToGetProductByIdInput(*GetProductByIdRequest) *GetProductByIdInput
	ToGetProductBySlugInput(*GetProductBySlugRequest) *GetProductBySlugInput
	ToUpdateProductInput(*UpdateProductRequest) *UpdateProductInput
	ToDeleteProductInput(*DeleteProductRequest) *DeleteProductInput
	ToGetProductsByIdsInput(*GetProductsByIdsRequest) *GetProductsByIdsInput
	ToVirtualTryOnInput(*VirtualTryOnRequest) *VirtualTryOnInput
	ToSearchProductsInput(*SearchProductsRequest) *SearchProductsInput
	ToAutocompleteProductsInput(*AutocompleteProductsRequest) *AutocompleteProductsInput

	ToGetAllProductResponse(*GetAllProductResponse) *productv1.GetAllProductResponse
	ToCreateProductResponse(*CreateProductResponse) *productv1.CreateProductResponse
	ToGetProductByIdResponse(*GetProductByIdResponse) *productv1.GetProductByIdResponse
	ToGetProductBySlugResponse(*GetProductBySlugResponse) *productv1.GetProductBySlugResponse
	ToUpdateProductResponse(*UpdateProductResponse) *productv1.UpdateProductResponse
	ToGetProductsByIdsResponse(*GetProductsByIdsResponse) *productv1.GetProductsByIdsResponse
	ToVirtualTryOnResponse(*VirtualTryOnResponse) *productv1.VirtualTryOnResponse
	ToSearchProductsResponse(*SearchProductsResponse) *productv1.SearchProductsResponse
	ToAutocompleteProductsResponse(*AutocompleteProductsResponse) *productv1.AutocompleteProductsResponse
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
	ToCheckProductExistsParams(*CheckProductExistsParams) *sqlc.CheckProductExistsParams
	ToCheckProductSlugExistsParams(*CheckProductSlugExistsParams) *sqlc.CheckProductSlugExistsParams
	ToCountProductsParams(*CountProductsParams) *sqlc.CountProductsParams
	ToCreateProductParams(*CreateProductParams) *sqlc.CreateProductParams
	ToDeleteProductParams(*DeleteProductParams) *sqlc.DeleteProductParams
	ToGetAllProductsParams(*GetAllProductsParams) *sqlc.GetAllProductsParams
	ToGetProductByIdParams(*GetProductByIdParams) *sqlc.GetProductByIdParams
	ToGetProductBySlugParams(*GetProductBySlugParams) *sqlc.GetProductBySlugParams
	ToGetProductsByIdsParams(*GetProductsByIdsParams) *sqlc.GetProductsByIdsParams
	ToUpdateProductParams(*UpdateProductParams) *sqlc.UpdateProductParams
	ToCreateVirtualTryOnParams(*CreateVirtualTryOnParams) *sqlc.CreateVirtualTryOnParams
	ToSearchProductsParams(*SearchProductsParams) *sqlc.SearchProductsParams
	ToCountSearchProductsParams(*CountSearchProductsParams) *sqlc.CountSearchProductsParams
	ToAutocompleteProductsParams(*AutocompleteProductsParams) *sqlc.AutocompleteProductsParams

	ToCreateProductResult(*sqlc.CreateProductRow) *CreateProductResult
	ToGetAllProductsResult([]*sqlc.GetAllProductsRow) []*GetAllProductsResult
	ToGetProductByIdResult(*sqlc.GetProductByIdRow) *GetProductByIdResult
	ToGetProductBySlugResult(*sqlc.GetProductBySlugRow) *GetProductBySlugResult
	ToGetProductsByIdsResult([]*sqlc.GetProductsByIdsRow) []*GetProductsByIdsResult
	ToUpdateProductResult(*sqlc.UpdateProductRow) *UpdateProductResult
	ToCreateVirtualTryOn(*sqlc.CreateVirtualTryOnRow) *CreateVirtualTryOnResult
	ToSearchProductsResult([]*sqlc.SearchProductsRow) []*SearchProductsResult
	ToAutocompleteProductsResult([]*sqlc.AutocompleteProductsRow) []*AutocompleteProductsResult
}
