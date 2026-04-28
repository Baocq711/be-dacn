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
	ToListTagsInput(*ListTagsRequest) *ListTagsInput
	// goverter:autoMap Body
	ToCreateTagInput(*CreateTagRequest) *CreateTagInput
	// goverter:autoMap Uri
	ToGetTagByIdInput(*GetTagByIdRequest) *GetTagByIdInput
	// goverter:autoMap Uri
	ToGetTagBySlugInput(*GetTagBySlugRequest) *GetTagBySlugInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToUpdateTagInput(*UpdateTagRequest) *UpdateTagInput
	// goverter:autoMap Uri
	ToDeleteTagInput(*DeleteTagRequest) *DeleteTagInput
	// goverter:autoMap Uri
	ToListTagsByProductIdInput(*ListTagsByProductIdRequest) *ListTagsByProductIdInput
	// goverter:autoMap Uri
	ToAddProductTagInput(*AddProductTagRequest) *ProductTagInput
	// goverter:autoMap Uri
	ToRemoveProductTagInput(*RemoveProductTagRequest) *ProductTagInput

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
