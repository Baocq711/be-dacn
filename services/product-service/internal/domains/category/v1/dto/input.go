package dto

import (
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type CreateCategoryInput struct {
	Name     string
	Slug     *string
	ParentId *uuid.UUID
}

type GetCategoryByIdInput struct {
	CategoryId uuid.UUID
}

type GetCategoryBySlugInput struct {
	Slug string
}

type ListCategoriesInput struct {
	PaginationRequest *grpcDto.PaginationRequest
	OrderBy           *string
}

type UpdateCategoryInput struct {
	CategoryId uuid.UUID
	Name       *string
	Slug       *string
	ParentId   *uuid.UUID
	IsActive   *bool
}

type DeleteCategoryInput struct {
	CategoryId uuid.UUID
}
