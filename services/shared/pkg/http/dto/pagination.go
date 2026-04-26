package dto

import (
	"time"
)

type PaginationRequest struct {
	Page        *int64     `form:"page" validate:"omitempty,gt=0" mod:"default=1"`
	Limit       *int64     `form:"limit" validate:"omitempty,gt=0" mod:"default=10"`
	Order       *Order     `form:"order" validate:"omitempty,oneof=0 1" mod:"lower"`
	Search      *string    `form:"search" validate:"omitempty,max=255" mod:"trim"`
	CreatedFrom *time.Time `form:"created_from" validate:"omitempty" mod:"trim"`
	CreatedTo   *time.Time `form:"created_to" validate:"omitempty" mod:"trim"`
}

type PaginationResponse struct {
	CurrentPage int64 `json:"currentPage"`
	PageSize    int64 `json:"pageSize"`
	TotalItems  int64 `json:"totalItems"`
	TotalPages  int64 `json:"totalPages"`
}
