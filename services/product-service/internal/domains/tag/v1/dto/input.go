package dto

import (
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type CreateTagInput struct {
	Name        string
	Description *string
	Icon        *string
	Color       *string
}

type GetTagByIdInput struct {
	TagId uuid.UUID
}

type GetTagBySlugInput struct {
	Slug string
}

type ListTagsInput struct {
	*grpcDto.PaginationRequest
	OrderBy *string
}

type UpdateTagInput struct {
	TagId       uuid.UUID
	Name        *string
	Description *string
	Icon        *string
	Color       *string
	IsActive    *bool
}

type DeleteTagInput struct {
	TagId uuid.UUID
}

type AddProductTagInput struct {
	ProductId uuid.UUID
	TagId     uuid.UUID
}

type RemoveProductTagInput struct {
	ProductId uuid.UUID
	TagId     uuid.UUID
}

type ListTagsByProductIdInput struct {
	ProductId uuid.UUID
}
