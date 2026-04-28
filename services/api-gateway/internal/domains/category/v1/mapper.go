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
type HandlerMapper interface {
	// goverter:autoMap Query
	ToListCategoriesInput(*ListCategoriesRequest) *ListCategoriesInput
	// goverter:autoMap Body
	ToCreateCategoryInput(*CreateCategoryRequest) *CreateCategoryInput
	// goverter:autoMap Uri
	ToGetCategoryByIdInput(*GetCategoryByIdRequest) *GetCategoryByIdInput
	// goverter:autoMap Uri
	ToGetCategoryBySlugInput(*GetCategoryBySlugRequest) *GetCategoryBySlugInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToUpdateCategoryInput(*UpdateCategoryRequest) *UpdateCategoryInput
	// goverter:autoMap Uri
	ToDeleteCategoryInput(*DeleteCategoryRequest) *DeleteCategoryInput

	ToListCategoriesResponse(*ListCategoriesResult) *ListCategoriesResponse
	ToCreateCategoryResponse(*CreateCategoryResult) *CreateCategoryResponse
	ToGetCategoryByIdResponse(*GetCategoryByIdResult) *GetCategoryByIdResponse
	ToGetCategoryBySlugResponse(*GetCategoryBySlugResult) *GetCategoryBySlugResponse
	ToUpdateCategoryResponse(*UpdateCategoryResult) *UpdateCategoryResponse

	categoryToResponse(*Category) *CategoryResponse
}

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationResponse
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
type ClientMapper interface {
	ToListCategoriesRequest(*ListCategoriesInput) *productv1.CategoryServiceListCategoriesRequest
	ToCreateCategoryRequest(*CreateCategoryInput) *productv1.CreateCategoryRequest
	ToGetCategoryByIdRequest(*GetCategoryByIdInput) *productv1.CategoryServiceGetCategoryByIdRequest
	ToGetCategoryBySlugRequest(*GetCategoryBySlugInput) *productv1.CategoryServiceGetCategoryBySlugRequest
	ToUpdateCategoryRequest(*UpdateCategoryInput) *productv1.UpdateCategoryRequest
	ToDeleteCategoryRequest(*DeleteCategoryInput) *productv1.DeleteCategoryRequest

	ToListCategoriesResult(*productv1.CategoryServiceListCategoriesResponse) *ListCategoriesResult
	ToCreateCategoryResult(*productv1.CreateCategoryResponse) *CreateCategoryResult
	ToGetCategoryByIdResult(*productv1.CategoryServiceGetCategoryByIdResponse) *GetCategoryByIdResult
	ToGetCategoryBySlugResult(*productv1.CategoryServiceGetCategoryBySlugResponse) *GetCategoryBySlugResult
	ToUpdateCategoryResult(*productv1.UpdateCategoryResponse) *UpdateCategoryResult

	categoryResponseToResult(*productv1.Category) *Category
}
