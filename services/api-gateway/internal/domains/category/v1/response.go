package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type ListCategoriesResponse struct {
	Categories         []*CategoryResponse     `json:"categories"`
	PaginationResponse *dto.PaginationResponse `json:"paginationResponse"`
}

type CreateCategoryResponse struct {
	Category *CategoryResponse `json:"category"`
}

type GetCategoryByIdResponse struct {
	Category *CategoryResponse `json:"category"`
}

type GetCategoryBySlugResponse struct {
	Category *CategoryResponse `json:"category"`
}

type UpdateCategoryResponse struct {
	Category *CategoryResponse `json:"category"`
}

type CategoryResponse struct {
	CategoryId string     `json:"id"`
	Name       string     `json:"name"`
	Slug       string     `json:"slug"`
	Path       string     `json:"path"`
	Level      int64      `json:"level"`
	IsActive   bool       `json:"isActive"`
	CreatedAt  *time.Time `json:"createdAt,omitempty"`
	UpdatedAt  *time.Time `json:"updatedAt,omitempty"`
}
