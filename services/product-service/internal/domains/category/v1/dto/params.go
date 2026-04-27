package dto

import (
	"github.com/google/uuid"
)

type CheckCategoryHasChildrenParams struct {
	CategoryId uuid.UUID
}

type CheckCategoryHasProductsParams struct {
	CategoryId *uuid.UUID
}

type CheckCategoryExistsByIdParams struct {
	CategoryId uuid.UUID
}

type CheckCategoryExistsBySlugParams struct {
	Slug              string
	ExcludeCategoryId *uuid.UUID
}

type CountCategoriesParams struct {
	Search *string
}

type CreateCategoryParams struct {
	Name  string
	Slug  string
	Path  string
	Level *int64
}

type DeleteCategoryParams struct {
	CategoryId uuid.UUID
}

type GetCategoryByIdParams struct {
	CategoryId uuid.UUID
}

type GetCategoryBySlugParams struct {
	Slug string
}

type ListCategoriesParams struct {
	Search *string
	Offset int64
	Limit  int64
}

type UpdateCategoryParams struct {
	Name       *string
	Slug       *string
	Path       *string
	Level      *int64
	IsActive   *bool
	CategoryId uuid.UUID
}

type UpdateDescendantPathsParams struct {
	NewPath    string
	OldPath    string
	CategoryId uuid.UUID
}

type GetCategoryPathByIdParams struct {
	CategoryId uuid.UUID
}

type GetCategoryPathBySlugParams struct {
	Slug string
}
