package v1

import "github.com/Baocq711/be-dacn/shared/pkg/http/dto"

type ListTagsQuery struct {
	*dto.PaginationRequest
	OrderBy *string `form:"orderBy" validate:"omitempty,oneof=created_at updated_at name"`
}

type ListTagsRequest struct {
	Query ListTagsQuery
}

type CreateTagBody struct {
	Name        string  `json:"name" validate:"required,min=1,max=255"`
	Description *string `json:"description,omitempty" validate:"omitempty,min=1"`
	Icon        *string `json:"icon,omitempty" validate:"omitempty,min=1"`
	Color       *string `json:"color,omitempty" validate:"omitempty,min=1"`
}

type CreateTagRequest struct {
	Body CreateTagBody
}

type GetTagByIdUri struct {
	TagId string `uri:"tagId" validate:"required,uuidv7"`
}

type GetTagByIdRequest struct {
	Uri GetTagByIdUri
}

type GetTagBySlugUri struct {
	Slug string `uri:"slug" validate:"required,slug,min=1,max=255"`
}

type GetTagBySlugRequest struct {
	Uri GetTagBySlugUri
}

type UpdateTagUri struct {
	TagId string `uri:"tagId" validate:"required,uuidv7"`
}

type UpdateTagBody struct {
	Name        *string `json:"name,omitempty" validate:"omitempty,min=1,max=255"`
	Description *string `json:"description,omitempty" validate:"omitempty,min=1"`
	Icon        *string `json:"icon,omitempty" validate:"omitempty,min=1"`
	Color       *string `json:"color,omitempty" validate:"omitempty,min=1"`
	IsActive    *bool   `json:"isActive,omitempty" validate:"omitempty"`
}

type UpdateTagRequest struct {
	Uri  UpdateTagUri
	Body UpdateTagBody
}

type DeleteTagUri struct {
	TagId string `uri:"tagId" validate:"required,uuidv7"`
}

type DeleteTagRequest struct {
	Uri DeleteTagUri
}

type ListTagsByProductIdUri struct {
	ProductId string `uri:"productId" validate:"required,uuidv7"`
}

type ListTagsByProductIdRequest struct {
	Uri ListTagsByProductIdUri
}

type AddProductTagUri struct {
	ProductId string `uri:"productId" validate:"required,uuidv7"`
	TagId     string `uri:"tagId" validate:"required,uuidv7"`
}

type AddProductTagRequest struct {
	Uri AddProductTagUri
}

type RemoveProductTagUri struct {
	ProductId string `uri:"productId" validate:"required,uuidv7"`
	TagId     string `uri:"tagId" validate:"required,uuidv7"`
}

type RemoveProductTagRequest struct {
	Uri RemoveProductTagUri
}
