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
	ToListTagsInput(*ListTagsQuery) *ListTagsInput
	ToCreateTagInput(*CreateTagRequest) *CreateTagInput
	ToGetTagByIdInput(*GetTagByIdUri) *GetTagByIdInput
	ToGetTagBySlugInput(*GetTagBySlugUri) *GetTagBySlugInput

	// goverter:autoMap Request
	ToUpdateTagInput(*UpdateTagMapperRequest) *UpdateTagInput

	ToDeleteTagInput(*DeleteTagUri) *DeleteTagInput
	ToListTagsByProductIdInput(*ListTagsByProductIdUri) *ListTagsByProductIdInput
	ToAddProductTagInput(*AddProductTagUri) *ProductTagInput
	ToRemoveProductTagInput(*RemoveProductTagUri) *ProductTagInput

	ToListTagsResponse(*ListTagsResult) *ListTagsResponse
	ToCreateTagResponse(*CreateTagResult) *CreateTagResponse
	ToGetTagByIdResponse(*GetTagByIdResult) *GetTagByIdResponse
	ToGetTagBySlugResponse(*GetTagBySlugResult) *GetTagBySlugResponse
	ToUpdateTagResponse(*UpdateTagResult) *UpdateTagResponse
	ToListTagsByProductIdResponse(*ListTagsByProductIdResult) *ListTagsByProductIdResponse

	tagToResponse(*Tag) *TagResponse
}

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationResponse
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
type ClientMapper interface {
	ToListTagsRequest(*ListTagsInput) *productv1.ListTagsRequest
	ToCreateTagRequest(*CreateTagInput) *productv1.CreateTagRequest
	ToGetTagByIdRequest(*GetTagByIdInput) *productv1.GetTagByIdRequest
	ToGetTagBySlugRequest(*GetTagBySlugInput) *productv1.GetTagBySlugRequest
	ToUpdateTagRequest(*UpdateTagInput) *productv1.UpdateTagRequest
	ToDeleteTagRequest(*DeleteTagInput) *productv1.DeleteTagRequest
	ToListTagsByProductIdRequest(*ListTagsByProductIdInput) *productv1.ListTagsByProductIdRequest
	ToAddProductTagRequest(*ProductTagInput) *productv1.AddProductTagRequest
	ToRemoveProductTagRequest(*ProductTagInput) *productv1.RemoveProductTagRequest

	ToListTagsResult(*productv1.ListTagsResponse) *ListTagsResult
	ToCreateTagResult(*productv1.CreateTagResponse) *CreateTagResult
	ToGetTagByIdResult(*productv1.GetTagByIdResponse) *GetTagByIdResult
	ToGetTagBySlugResult(*productv1.GetTagBySlugResponse) *GetTagBySlugResult
	ToUpdateTagResult(*productv1.UpdateTagResponse) *UpdateTagResult
	ToListTagsByProductIdResult(*productv1.ListTagsByProductIdResponse) *ListTagsByProductIdResult

	tagResponseToResult(*productv1.Tag) *Tag
}
