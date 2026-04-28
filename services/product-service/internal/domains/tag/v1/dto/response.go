package dto

import (
	"time"

	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type CreateTagResponse struct {
	Tag *Tag
}

type GetTagResponse struct {
	Tag *Tag
}

type ListTagsResponse struct {
	Tags               []*Tag
	PaginationResponse *grpcDto.PaginationResponse
}

type UpdateTagResponse struct {
	Tag *Tag
}

type ListTagsByProductIdResponse struct {
	Tags []*Tag
}

type Tag struct {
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
