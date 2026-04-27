package dto

import (
	"time"

	"github.com/google/uuid"
)

type CreateTagResult struct {
	TagId       uuid.UUID
	Name        string
	Slug        string
	Description *string
	Icon        *string
	Color       *string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type GetTagByIdResult struct {
	TagId       uuid.UUID
	Name        string
	Slug        string
	Description *string
	Icon        *string
	Color       *string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type GetTagBySlugResult struct {
	TagId       uuid.UUID
	Name        string
	Slug        string
	Description *string
	Icon        *string
	Color       *string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type ListTagsResult struct {
	TagId       uuid.UUID
	Name        string
	Slug        string
	Description *string
	Icon        *string
	Color       *string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type ListTagsByProductIdResult struct {
	TagId       uuid.UUID
	Name        string
	Slug        string
	Description *string
	Icon        *string
	Color       *string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type UpdateTagResult struct {
	TagId       uuid.UUID
	Name        string
	Slug        string
	Description *string
	Icon        *string
	Color       *string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
