package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type ListTagsInput struct {
	*dto.PaginationRequest
	OrderBy *string
}

type ListTagsResult struct {
	Tags               []*Tag
	PaginationResponse *dto.PaginationResponse
}

type CreateTagInput struct {
	Name        string
	Description *string
	Icon        *string
	Color       *string
}

type CreateTagResult struct {
	Tag *Tag
}

type GetTagByIdInput struct {
	TagId string
}

type GetTagByIdResult struct {
	Tag *Tag
}

type GetTagBySlugInput struct {
	Slug string
}

type GetTagBySlugResult struct {
	Tag *Tag
}

type UpdateTagInput struct {
	TagId       string
	Name        *string
	Description *string
	Icon        *string
	Color       *string
	IsActive    *bool
}

type UpdateTagResult struct {
	Tag *Tag
}

type DeleteTagInput struct {
	TagId string
}

type ListTagsByProductIdInput struct {
	ProductId string
}

type ListTagsByProductIdResult struct {
	Tags []*Tag
}

type ProductTagInput struct {
	ProductId string
	TagId     string
}

type Tag struct {
	TagId       string
	Name        string
	Slug        string
	Description *string
	Icon        *string
	Color       *string
	IsActive    bool
	CreatedAt   *time.Time
	UpdatedAt   *time.Time
}
