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
	ToCreateVariantRequest(*productv1.CreateVariantRequest) *CreateVariantRequest
	ToGetVariantByIdRequest(*productv1.GetVariantByIdRequest) *GetVariantByIdRequest
	ToGetVariantBySkuRequest(*productv1.GetVariantBySkuRequest) *GetVariantBySkuRequest
	ToListVariantsByProductIdRequest(*productv1.ListVariantsByProductIdRequest) *ListVariantsByProductIdRequest
	ToUpdateVariantRequest(*productv1.UpdateVariantRequest) *UpdateVariantRequest
	ToDeleteVariantRequest(*productv1.DeleteVariantRequest) *DeleteVariantRequest
	ToGetVariantsByIdsRequest(*productv1.GetVariantsByIdsRequest) *GetVariantsByIdsRequest

	ToCreateVariantInput(*CreateVariantRequest) *CreateVariantInput
	ToGetVariantByIdInput(*GetVariantByIdRequest) *GetVariantByIdInput
	ToGetVariantBySkuInput(*GetVariantBySkuRequest) *GetVariantBySkuInput
	ToListVariantsByProductIdInput(*ListVariantsByProductIdRequest) *ListVariantsByProductIdInput
	ToUpdateVariantInput(*UpdateVariantRequest) *UpdateVariantInput
	ToDeleteVariantInput(*DeleteVariantRequest) *DeleteVariantInput
	ToGetVariantsByIdsInput(*GetVariantsByIdsRequest) *GetVariantsByIdsInput

	ToCreateVariantResponse(*CreateVariantResponse) *productv1.CreateVariantResponse
	ToGetVariantByIdResponse(*GetVariantResponse) *productv1.GetVariantByIdResponse
	ToGetVariantBySkuResponse(*GetVariantResponse) *productv1.GetVariantBySkuResponse
	ToListVariantsByProductIdResponse(*ListVariantsResponse) *productv1.ListVariantsByProductIdResponse
	ToUpdateVariantResponse(*UpdateVariantResponse) *productv1.UpdateVariantResponse
	ToGetVariantsByIdsResponse(*GetVariantsByIdsResponse) *productv1.GetVariantsByIdsResponse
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
	ToCheckSkuExistsParams(*CheckSkuExistsParams) *sqlc.CheckSkuExistsParams
	ToCheckSkuExistsExcludeIdParams(*CheckSkuExistsExcludeIdParams) *sqlc.CheckSkuExistsExcludeIdParams
	ToCountVariantsByProductIdParams(*CountVariantsByProductIdParams) *sqlc.CountVariantsByProductIdParams
	ToCreateVariantParams(*CreateVariantParams) *sqlc.CreateVariantParams
	ToCreateVariantsWithBatchOneParams([]*CreateVariantsWithBatchOneParams) []*sqlc.CreateVariantsWithBatchOneParams
	ToDeleteVariantParams(*DeleteVariantParams) *sqlc.DeleteVariantParams
	ToDeleteVariantsByProductIdParams(*DeleteVariantsByProductIdParams) *sqlc.DeleteVariantsByProductIdParams
	ToGetVariantByIdParams(*GetVariantByIdParams) *sqlc.GetVariantByIdParams
	ToGetVariantBySkuParams(*GetVariantBySkuParams) *sqlc.GetVariantBySkuParams
	ToGetVariantsByIdsParams(*GetVariantsByIdsParams) *sqlc.GetVariantsByIdsParams
	ToListVariantsByProductIdParams(*ListVariantsByProductIdParams) *sqlc.ListVariantsByProductIdParams
	ToListVariantsByProductIdsParams(*ListVariantsByProductIdsParams) *sqlc.ListVariantsByProductIdsParams
	ToUpdateVariantParams(*UpdateVariantParams) *sqlc.UpdateVariantParams
	ToUpsertVariantsByProductIdBatchOneParams([]*UpsertVariantsByProductIdBatchOneParams) []*sqlc.UpsertVariantsByProductIdBatchOneParams
	ToSoftDeleteMissingVariantsParams(*SoftDeleteMissingVariantsParams) *sqlc.SoftDeleteMissingVariantsParams
	ToSoftDeleteMissingVariantsByIdsParams(*SoftDeleteMissingVariantsByIdsParams) *sqlc.SoftDeleteMissingVariantsByIdsParams

	ToCreateVariantResult(*sqlc.CreateVariantRow) *CreateVariantResult
	ToCreateVariantsWithBatchOneResult([]*sqlc.CreateVariantsWithBatchOneRow) []*CreateVariantsWithBatchOneResult
	ToGetVariantByIdResult(*sqlc.GetVariantByIdRow) *GetVariantByIdResult
	ToGetVariantBySkuResult(*sqlc.GetVariantBySkuRow) *GetVariantBySkuResult
	ToGetVariantsByIdsResult([]*sqlc.GetVariantsByIdsRow) []*GetVariantsByIdsResult
	ToListVariantsByProductIdResult([]*sqlc.ListVariantsByProductIdRow) []*ListVariantsByProductIdResult
	ToListVariantsByProductIdsResult([]*sqlc.ListVariantsByProductIdsRow) []*ListVariantsByProductIdsResult
	ToUpdateVariantResult(*sqlc.UpdateVariantRow) *UpdateVariantResult
	ToUpsertVariantsByProductIdBatchOneResult([]*sqlc.UpsertVariantsByProductIdBatchOneRow) []*UpsertVariantsByProductIdBatchOneResult
}
