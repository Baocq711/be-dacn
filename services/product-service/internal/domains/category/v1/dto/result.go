package dto

import (
	"time"

	"github.com/google/uuid"
)

type CreateCategoryResult struct {
	CategoryId uuid.UUID
	Name       string
	Slug       string
	Path       string
	Level      int64
	IsActive   bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type GetCategoryByIdResult struct {
	CategoryId uuid.UUID
	Name       string
	Slug       string
	Path       string
	Level      int64
	IsActive   bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type GetCategoryBySlugResult struct {
	CategoryId uuid.UUID
	Name       string
	Slug       string
	Path       string
	Level      int64
	IsActive   bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type ListCategoriesResult struct {
	CategoryId uuid.UUID
	Name       string
	Slug       string
	Path       string
	Level      int64
	IsActive   bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type UpdateCategoryResult struct {
	CategoryId uuid.UUID
	Name       string
	Slug       string
	Path       string
	Level      int64
	IsActive   bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type GetCategoryPathByIdResult struct {
	Path string
}

type GetCategoryPathBySlugResult struct {
	Path string
}
