package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type ListCategoriesInput struct {
	*dto.PaginationRequest
	OrderBy *string
}

type ListCategoriesResult struct {
	Categories         []*Category
	PaginationResponse *dto.PaginationResponse
}

type CreateCategoryInput struct {
	Name     string
	Slug     *string
	ParentId *string
}

type CreateCategoryResult struct {
	Category *Category
}

type GetCategoryByIdInput struct {
	CategoryId string
}

type GetCategoryByIdResult struct {
	Category *Category
}

type GetCategoryBySlugInput struct {
	Slug string
}

type GetCategoryBySlugResult struct {
	Category *Category
}

type UpdateCategoryInput struct {
	CategoryId string
	Name       *string
	Slug       *string
	ParentId   *string
	IsActive   *bool
}

type UpdateCategoryResult struct {
	Category *Category
}

type DeleteCategoryInput struct {
	CategoryId string
}

type Category struct {
	CategoryId string
	Name       string
	Slug       string
	Path       string
	Level      int64
	IsActive   bool
	CreatedAt  *time.Time
	UpdatedAt  *time.Time
}
