package dto

import dto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"

type CreateTagRequest struct {
	Name        string  `validate:"required,min=1,max=255"`
	Description *string `validate:"omitempty,max=1000"`
	Icon        *string `validate:"omitempty,max=255"`
	Color       *string `validate:"omitempty,max=50"`
}

type GetTagByIdRequest struct {
	TagId string `validate:"required,uuidv7" mod:"trim"`
}

type GetTagBySlugRequest struct {
	Slug string `validate:"required,min=1" mod:"trim"`
}

type ListTagsRequest struct {
	*dto.PaginationRequest
	OrderBy *string `validate:"omitempty,oneof=created_at updated_at name" mod:"trim"`
}

type UpdateTagRequest struct {
	TagId       string  `validate:"required,uuidv7" mod:"trim"`
	Name        *string `validate:"omitempty,min=1,max=255"`
	Description *string `validate:"omitempty,max=1000"`
	Icon        *string `validate:"omitempty,max=255"`
	Color       *string `validate:"omitempty,max=50"`
	IsActive    *bool
}

type DeleteTagRequest struct {
	TagId string `validate:"required,uuidv7" mod:"trim"`
}

type AddProductTagRequest struct {
	ProductId string `validate:"required,uuidv7" mod:"trim"`
	TagId     string `validate:"required,uuidv7" mod:"trim"`
}

type RemoveProductTagRequest struct {
	ProductId string `validate:"required,uuidv7" mod:"trim"`
	TagId     string `validate:"required,uuidv7" mod:"trim"`
}

type ListTagsByProductIdRequest struct {
	ProductId string `validate:"required,uuidv7" mod:"trim"`
}
