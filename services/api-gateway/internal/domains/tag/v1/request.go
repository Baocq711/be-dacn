package v1

import "github.com/Baocq711/be-dacn/shared/pkg/http/dto"

type ListTagsQuery struct {
	*dto.PaginationRequest
	OrderBy *string `form:"orderBy" validate:"omitempty,oneof=name slug created_at updated_at"`
}

type CreateTagRequest struct {
	Name        string  `json:"name" validate:"required,min=1,max=255"`
	Description *string `json:"description,omitempty" validate:"omitempty,min=1"`
	Icon        *string `json:"icon,omitempty" validate:"omitempty,min=1,max=255"`
	Color       *string `json:"color,omitempty" validate:"omitempty,min=1,max=50"`
}

type GetTagByIdUri struct {
	TagId string `uri:"tagId" validate:"required,uuidv7"`
}

type GetTagBySlugUri struct {
	Slug string `uri:"slug" validate:"required,slug,min=1,max=255"`
}

type UpdateTagUri struct {
	TagId string `uri:"tagId" validate:"required,uuidv7"`
}

type UpdateTagRequest struct {
	Name        *string `json:"name,omitempty" validate:"omitempty,min=1,max=255"`
	Description *string `json:"description,omitempty" validate:"omitempty,min=1"`
	Icon        *string `json:"icon,omitempty" validate:"omitempty,min=1,max=255"`
	Color       *string `json:"color,omitempty" validate:"omitempty,min=1,max=50"`
	IsActive    *bool   `json:"isActive,omitempty" validate:"omitempty"`
}

type UpdateTagMapperRequest struct {
	TagId   string
	Request UpdateTagRequest
}

type DeleteTagUri struct {
	TagId string `uri:"tagId" validate:"required,uuidv7"`
}

type ListTagsByProductIdUri struct {
	ProductId string `uri:"productId" validate:"required,uuidv7"`
}

type AddProductTagUri struct {
	ProductId string `uri:"productId" validate:"required,uuidv7"`
	TagId     string `uri:"tagId" validate:"required,uuidv7"`
}

type RemoveProductTagUri struct {
	ProductId string `uri:"productId" validate:"required,uuidv7"`
	TagId     string `uri:"tagId" validate:"required,uuidv7"`
}
