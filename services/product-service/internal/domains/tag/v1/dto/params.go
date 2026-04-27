package dto

import (
	"github.com/google/uuid"
)

type AddProductTagParams struct {
	ProductId uuid.UUID
	TagId     uuid.UUID
}

type CheckProductTagExistsParams struct {
	ProductId uuid.UUID
	TagId     uuid.UUID
}

type CheckTagSlugExistsParams struct {
	Slug string
}

type CountTagsParams struct {
	Search *string
}

type CreateTagParams struct {
	Name        string
	Slug        string
	Description *string
	Icon        *string
	Color       *string
}

type DeleteTagParams struct {
	TagId uuid.UUID
}

type GetTagByIdParams struct {
	TagId uuid.UUID
}

type GetTagBySlugParams struct {
	Slug string
}

type ListTagsParams struct {
	Search  *string
	OrderBy *string
	Order   *string
	Offset  int64
	Limit   int64
}

type ListTagsByProductIdParams struct {
	ProductId uuid.UUID
}

type RemoveProductTagParams struct {
	ProductId uuid.UUID
	TagId     uuid.UUID
}

type UpdateTagParams struct {
	Name        *string
	Slug        *string
	Description *string
	Icon        *string
	Color       *string
	IsActive    *bool
	TagId       uuid.UUID
}
