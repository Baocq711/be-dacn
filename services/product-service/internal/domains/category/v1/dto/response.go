package dto

import (
	"time"

	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type CreateCategoryResponse struct {
	Category *Category
}

type GetCategoryResponse struct {
	Category *Category
}

type ListCategoriesResponse struct {
	Categories         []*Category
	PaginationResponse *grpcDto.PaginationResponse
}

type UpdateCategoryResponse struct {
	Category *Category
}

type Category struct {
	CategoryId uuid.UUID
	Name       string
	Slug       string
	Path       string
	Level      int64
	IsActive   bool
	CreatedAt  *time.Time
	UpdatedAt  *time.Time
}
