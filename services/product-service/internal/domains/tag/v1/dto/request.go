package dto

import grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"

type CreateTagRequest struct {
	Name        string  `field:"name" validate:"required,min=1,max=255" mod:"trim"`
	Description *string `field:"description" validate:"omitempty,max=1000" mod:"trim"`
	Icon        *string `field:"icon" validate:"omitempty,max=255" mod:"trim"`
	Color       *string `field:"color" validate:"omitempty,max=50" mod:"trim"`
}

type GetTagByIdRequest struct {
	TagId string `field:"tagId" validate:"required,uuidv7" mod:"trim"`
}

type GetTagBySlugRequest struct {
	Slug string `field:"slug" validate:"required,min=1" mod:"trim,slug"`
}

type ListTagsRequest struct {
	*grpcDto.PaginationRequest `field:"paginationRequest"`
	OrderBy                    *string `field:"orderBy" validate:"omitempty,oneof=created_at updated_at name" mod:"trim"`
}

type UpdateTagRequest struct {
	TagId       string  `field:"tagId" validate:"required,uuidv7" mod:"trim"`
	Name        *string `field:"name" validate:"omitempty,min=1,max=255" mod:"trim"`
	Description *string `field:"description" validate:"omitempty,max=1000" mod:"trim"`
	Icon        *string `field:"icon" validate:"omitempty,max=255" mod:"trim"`
	Color       *string `field:"color" validate:"omitempty,max=50" mod:"trim"`
	IsActive    *bool   `field:"isActive" validate:"omitempty"`
}

type DeleteTagRequest struct {
	TagId string `field:"tagId" validate:"required,uuidv7" mod:"trim"`
}

type AddProductTagRequest struct {
	ProductId string `field:"productId" validate:"required,uuidv7" mod:"trim"`
	TagId     string `field:"tagId" validate:"required,uuidv7" mod:"trim"`
}

type RemoveProductTagRequest struct {
	ProductId string `field:"productId" validate:"required,uuidv7" mod:"trim"`
	TagId     string `field:"tagId" validate:"required,uuidv7" mod:"trim"`
}

type ListTagsByProductIdRequest struct {
	ProductId string `field:"productId" validate:"required,uuidv7" mod:"trim"`
}
