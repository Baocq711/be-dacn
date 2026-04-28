package dto

import grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"

type CreateTagRequest struct {
	Name        string  `validate:"required,min=1,max=255" mod:"trim"`
	Description *string `validate:"omitempty,max=1000" mod:"trim"`
	Icon        *string `validate:"omitempty,max=255" mod:"trim"`
	Color       *string `validate:"omitempty,max=50" mod:"trim"`
}

type GetTagByIdRequest struct {
	TagId string `validate:"required,uuidv7" mod:"trim"`
}

type GetTagBySlugRequest struct {
	Slug string `validate:"required,min=1" mod:"trim,slug"`
}

type ListTagsRequest struct {
	*grpcDto.PaginationRequest
	OrderBy *string `validate:"omitempty,oneof=created_at updated_at name" mod:"trim"`
}

type UpdateTagRequest struct {
	TagId       string  `validate:"required,uuidv7" mod:"trim"`
	Name        *string `validate:"omitempty,min=1,max=255" mod:"trim"`
	Description *string `validate:"omitempty,max=1000" mod:"trim"`
	Icon        *string `validate:"omitempty,max=255" mod:"trim"`
	Color       *string `validate:"omitempty,max=50" mod:"trim"`
	IsActive    *bool   `validate:"omitempty"`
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
