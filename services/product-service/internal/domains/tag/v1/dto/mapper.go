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
	ToCreateTagRequest(*productv1.CreateTagRequest) *CreateTagRequest
	ToGetTagByIdRequest(*productv1.GetTagByIdRequest) *GetTagByIdRequest
	ToGetTagBySlugRequest(*productv1.GetTagBySlugRequest) *GetTagBySlugRequest
	ToListTagsRequest(*productv1.ListTagsRequest) *ListTagsRequest
	ToUpdateTagRequest(*productv1.UpdateTagRequest) *UpdateTagRequest
	ToDeleteTagRequest(*productv1.DeleteTagRequest) *DeleteTagRequest
	ToAddProductTagRequest(*productv1.AddProductTagRequest) *AddProductTagRequest
	ToRemoveProductTagRequest(*productv1.RemoveProductTagRequest) *RemoveProductTagRequest
	ToListTagsByProductIdRequest(*productv1.ListTagsByProductIdRequest) *ListTagsByProductIdRequest

	ToCreateTagInput(*CreateTagRequest) *CreateTagInput
	ToGetTagByIdInput(*GetTagByIdRequest) *GetTagByIdInput
	ToGetTagBySlugInput(*GetTagBySlugRequest) *GetTagBySlugInput
	ToListTagsInput(*ListTagsRequest) *ListTagsInput
	ToUpdateTagInput(*UpdateTagRequest) *UpdateTagInput
	ToDeleteTagInput(*DeleteTagRequest) *DeleteTagInput
	ToAddProductTagInput(*AddProductTagRequest) *AddProductTagInput
	ToRemoveProductTagInput(*RemoveProductTagRequest) *RemoveProductTagInput
	ToListTagsByProductIdInput(*ListTagsByProductIdRequest) *ListTagsByProductIdInput

	ToCreateTagResponse(*CreateTagResponse) *productv1.CreateTagResponse
	ToGetTagByIdResponse(*GetTagResponse) *productv1.GetTagByIdResponse
	ToGetTagBySlugResponse(*GetTagResponse) *productv1.GetTagBySlugResponse
	ToListTagsResponse(*ListTagsResponse) *productv1.ListTagsResponse
	ToUpdateTagResponse(*UpdateTagResponse) *productv1.UpdateTagResponse
	ToListTagsByProductIdResponse(*ListTagsByProductIdResponse) *productv1.ListTagsByProductIdResponse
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
	ToAddProductTagParams(*AddProductTagParams) *sqlc.AddProductTagParams
	ToCheckProductTagExistsParams(*CheckProductTagExistsParams) *sqlc.CheckProductTagExistsParams
	ToCheckTagSlugExistsParams(*CheckTagSlugExistsParams) *sqlc.CheckTagSlugExistsParams
	ToCountTagsParams(*CountTagsParams) *sqlc.CountTagsParams
	ToCreateTagParams(*CreateTagParams) *sqlc.CreateTagParams
	ToDeleteTagParams(*DeleteTagParams) *sqlc.DeleteTagParams
	ToGetTagByIdParams(*GetTagByIdParams) *sqlc.GetTagByIdParams
	ToGetTagBySlugParams(*GetTagBySlugParams) *sqlc.GetTagBySlugParams
	ToListTagsParams(*ListTagsParams) *sqlc.ListTagsParams
	ToListTagsByProductIdParams(*ListTagsByProductIdParams) *sqlc.ListTagsByProductIdParams
	ToRemoveProductTagParams(*RemoveProductTagParams) *sqlc.RemoveProductTagParams
	ToUpdateTagParams(*UpdateTagParams) *sqlc.UpdateTagParams

	ToCreateTagResult(*sqlc.CreateTagRow) *CreateTagResult
	ToGetTagByIdResult(*sqlc.GetTagByIdRow) *GetTagByIdResult
	ToGetTagBySlugResult(*sqlc.GetTagBySlugRow) *GetTagBySlugResult
	ToListTagsResult([]*sqlc.ListTagsRow) []*ListTagsResult
	ToListTagsByProductIdResult([]*sqlc.ListTagsByProductIdRow) []*ListTagsByProductIdResult
	ToUpdateTagResult(*sqlc.UpdateTagRow) *UpdateTagResult
}
