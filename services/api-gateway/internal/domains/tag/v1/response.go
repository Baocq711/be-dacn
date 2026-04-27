package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type ListTagsResponse struct {
	Tags               []*TagResponse          `json:"tags"`
	PaginationResponse *dto.PaginationResponse `json:"paginationResponse"`
}

type CreateTagResponse struct {
	Tag *TagResponse `json:"tag"`
}

type GetTagByIdResponse struct {
	Tag *TagResponse `json:"tag"`
}

type GetTagBySlugResponse struct {
	Tag *TagResponse `json:"tag"`
}

type UpdateTagResponse struct {
	Tag *TagResponse `json:"tag"`
}

type ListTagsByProductIdResponse struct {
	Tags []*TagResponse `json:"tags"`
}

type TagResponse struct {
	TagId       string     `json:"id"`
	Name        string     `json:"name"`
	Slug        string     `json:"slug"`
	Description *string    `json:"description,omitempty"`
	Icon        *string    `json:"icon,omitempty"`
	Color       *string    `json:"color,omitempty"`
	IsActive    bool       `json:"isActive"`
	CreatedAt   *time.Time `json:"createdAt,omitempty"`
	UpdatedAt   *time.Time `json:"updatedAt,omitempty"`
}
