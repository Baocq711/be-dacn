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
	ToCreateCategoryRequest(*productv1.CreateCategoryRequest) *CreateCategoryRequest
	ToGetCategoryByIdRequest(*productv1.CategoryServiceGetCategoryByIdRequest) *GetCategoryByIdRequest
	ToGetCategoryBySlugRequest(*productv1.CategoryServiceGetCategoryBySlugRequest) *GetCategoryBySlugRequest
	ToListCategoriesRequest(*productv1.CategoryServiceListCategoriesRequest) *ListCategoriesRequest
	ToManagementGetCategoryByIdRequest(*productv1.CategoryManagementServiceGetCategoryByIdRequest) *GetCategoryByIdRequest
	ToManagementGetCategoryBySlugRequest(*productv1.CategoryManagementServiceGetCategoryBySlugRequest) *GetCategoryBySlugRequest
	ToManagementListCategoriesRequest(*productv1.CategoryManagementServiceListCategoriesRequest) *ListCategoriesRequest
	ToUpdateCategoryRequest(*productv1.UpdateCategoryRequest) *UpdateCategoryRequest
	ToDeleteCategoryRequest(*productv1.DeleteCategoryRequest) *DeleteCategoryRequest

	ToCreateCategoryInput(*CreateCategoryRequest) *CreateCategoryInput
	ToGetCategoryByIdInput(*GetCategoryByIdRequest) *GetCategoryByIdInput
	ToGetCategoryBySlugInput(*GetCategoryBySlugRequest) *GetCategoryBySlugInput
	ToListCategoriesInput(*ListCategoriesRequest) *ListCategoriesInput
	ToUpdateCategoryInput(*UpdateCategoryRequest) *UpdateCategoryInput
	ToDeleteCategoryInput(*DeleteCategoryRequest) *DeleteCategoryInput

	ToCreateCategoryResponse(*CreateCategoryResponse) *productv1.CreateCategoryResponse
	ToCategoryServiceGetCategoryByIdResponse(*GetCategoryResponse) *productv1.CategoryServiceGetCategoryByIdResponse
	ToCategoryServiceGetCategoryBySlugResponse(*GetCategoryResponse) *productv1.CategoryServiceGetCategoryBySlugResponse
	ToCategoryServiceListCategoriesResponse(*ListCategoriesResponse) *productv1.CategoryServiceListCategoriesResponse
	ToCategoryManagementServiceGetCategoryByIdResponse(*GetCategoryResponse) *productv1.CategoryManagementServiceGetCategoryByIdResponse
	ToCategoryManagementServiceGetCategoryBySlugResponse(*GetCategoryResponse) *productv1.CategoryManagementServiceGetCategoryBySlugResponse
	ToCategoryManagementServiceListCategoriesResponse(*ListCategoriesResponse) *productv1.CategoryManagementServiceListCategoriesResponse
	ToUpdateCategoryResponse(*UpdateCategoryResponse) *productv1.UpdateCategoryResponse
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
	ToCheckCategoryHasChildrenParams(*CheckCategoryHasChildrenParams) *sqlc.CheckCategoryHasChildrenParams
	ToCheckCategoryHasProductsParams(*CheckCategoryHasProductsParams) *sqlc.CheckCategoryHasProductsParams
	ToCheckCategoryExistsByIdParams(*CheckCategoryExistsByIdParams) *sqlc.CheckCategoryExistsByIdParams
	ToCheckCategoryExistsBySlugParams(*CheckCategoryExistsBySlugParams) *sqlc.CheckCategoryExistsBySlugParams
	ToCountCategoriesParams(*CountCategoriesParams) *sqlc.CountCategoriesParams
	ToCreateCategoryParams(*CreateCategoryParams) *sqlc.CreateCategoryParams
	ToDeleteCategoryParams(*DeleteCategoryParams) *sqlc.DeleteCategoryParams
	ToGetCategoryByIdParams(*GetCategoryByIdParams) *sqlc.GetCategoryByIdParams
	ToGetCategoryBySlugParams(*GetCategoryBySlugParams) *sqlc.GetCategoryBySlugParams
	ToListCategoriesParams(*ListCategoriesParams) *sqlc.ListCategoriesParams
	ToUpdateCategoryParams(*UpdateCategoryParams) *sqlc.UpdateCategoryParams
	ToUpdateDescendantPathsParams(*UpdateDescendantPathsParams) *sqlc.UpdateDescendantPathsParams
	ToGetCategoryPathByIdParams(*GetCategoryPathByIdParams) *sqlc.GetCategoryPathByIdParams
	ToGetCategoryPathBySlugParams(*GetCategoryPathBySlugParams) *sqlc.GetCategoryPathBySlugParams

	ToCreateCategoryResult(*sqlc.CreateCategoryRow) *CreateCategoryResult
	ToGetCategoryByIdResult(*sqlc.GetCategoryByIdRow) *GetCategoryByIdResult
	ToGetCategoryBySlugResult(*sqlc.GetCategoryBySlugRow) *GetCategoryBySlugResult
	ToListCategoriesResult([]*sqlc.ListCategoriesRow) []*ListCategoriesResult
	ToUpdateCategoryResult(*sqlc.UpdateCategoryRow) *UpdateCategoryResult
}
