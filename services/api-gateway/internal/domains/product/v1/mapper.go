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
	// goverter:autoMap Query
	ToListProductsInput(*ListProductsRequest) *ListProductsInput
	// goverter:autoMap Body
	ToCreateProductInput(*CreateProductRequest) *CreateProductInput
	// goverter:autoMap Uri
	ToGetProductByIdInput(*GetProductByIdRequest) *GetProductByIdInput
	// goverter:autoMap Uri
	ToGetProductBySlugInput(*GetProductBySlugRequest) *GetProductBySlugInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToUpdateProductInput(*UpdateProductRequest) *UpdateProductInput
	// goverter:autoMap Uri
	ToDeleteProductInput(*DeleteProductRequest) *DeleteProductInput
	// goverter:autoMap Body
	ToVirtualTryOnInput(*VirtualTryOnRequest) *VirtualTryOnInput
	// goverter:autoMap Query
	ToSearchProductsInput(*SearchProductsRequest) *SearchProductsInput
	// goverter:autoMap Query
	ToAutocompleteProductsInput(*AutocompleteProductsRequest) *AutocompleteProductsInput

	ToListProductsResponse(*ListProductsResult) *ListProductsResponse
	ToCreateProductResponse(*CreateProductResult) *CreateProductResponse
	ToGetProductByIdResponse(*GetProductByIdResult) *GetProductByIdResponse
	ToGetProductBySlugResponse(*GetProductBySlugResult) *GetProductBySlugResponse
	ToUpdateProductResponse(*UpdateProductResult) *UpdateProductResponse
	ToVirtualTryOnResponse(*VirtualTryOnResult) *VirtualTryOnResponse
	ToSearchProductsResponse(*SearchProductsResult) *SearchProductsResponse
	ToAutocompleteProductsResponse(*AutocompleteProductsResult) *AutocompleteProductsResponse

	productVariantBodyToInput(*ProductVariantBody) *ProductVariantInput
	productToResponse(*Product) *ProductResponse
	productVariantToResponse(*ProductVariant) *ProductVariantResponse
	categoryToResponse(*Category) *CategoryResponse
	tagToResponse(*Tag) *TagResponse
	autocompleteSuggestionToResponse(*AutocompleteSuggestion) *AutocompleteSuggestionResponse
}

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationResponse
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
type ClientMapper interface {
	ToListProductsRequest(*ListProductsInput) *productv1.GetAllProductRequest
	ToCreateProductRequest(*CreateProductInput) *productv1.CreateProductRequest
	ToGetProductByIdRequest(*GetProductByIdInput) *productv1.GetProductByIdRequest
	ToGetProductBySlugRequest(*GetProductBySlugInput) *productv1.GetProductBySlugRequest
	ToUpdateProductRequest(*UpdateProductInput) *productv1.UpdateProductRequest
	ToDeleteProductRequest(*DeleteProductInput) *productv1.DeleteProductRequest
	ToVirtualTryOnRequest(*VirtualTryOnInput) *productv1.VirtualTryOnRequest
	ToSearchProductsRequest(*SearchProductsInput) *productv1.SearchProductsRequest
	ToAutocompleteProductsRequest(*AutocompleteProductsInput) *productv1.AutocompleteProductsRequest

	ToListProductsResult(*productv1.GetAllProductResponse) *ListProductsResult
	ToCreateProductResult(*productv1.CreateProductResponse) *CreateProductResult
	ToGetProductByIdResult(*productv1.GetProductByIdResponse) *GetProductByIdResult
	ToGetProductBySlugResult(*productv1.GetProductBySlugResponse) *GetProductBySlugResult
	ToUpdateProductResult(*productv1.UpdateProductResponse) *UpdateProductResult
	ToVirtualTryOnResult(*productv1.VirtualTryOnResponse) *VirtualTryOnResult
	ToSearchProductsResult(*productv1.SearchProductsResponse) *SearchProductsResult
	ToAutocompleteProductsResult(*productv1.AutocompleteProductsResponse) *AutocompleteProductsResult

	productVariantInputToCreateRequestVariant(*ProductVariantInput) *productv1.CreateProductRequest_Variant
	productVariantInputToUpdateRequestVariant(*ProductVariantInput) *productv1.UpdateProductRequest_Variant

	productResponseToResult(*productv1.Product) *Product
	productVariantResponseToResult(*productv1.Variant) *ProductVariant
	categoryResponseToResult(*productv1.Category) *Category
	tagResponseToResult(*productv1.Tag) *Tag
	autocompleteSuggestionResponseToResult(*productv1.AutocompleteProductsResponse_Suggestion) *AutocompleteSuggestion
}
