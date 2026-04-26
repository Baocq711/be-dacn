package dto

import (
	"time"
)

type PaginationRequest struct {
	Page        *int64     `json:"page" validate:"omitempty,gt=0" mod:"default=1"`
	Limit       *int64     `json:"limit" validate:"omitempty,gt=0" mod:"default=10"`
	Order       *Order     `json:"order" validate:"omitempty,oneof=0 1" mod:"lower"`
	Search      *string    `json:"search" validate:"omitempty,max=255" mod:"trim"`
	CreatedFrom *time.Time `json:"createdFrom" validate:"omitempty" mod:"trim"`
	CreatedTo   *time.Time `json:"createdTo" validate:"omitempty" mod:"trim"`
}

type PaginationResponse struct {
	CurrentPage int64 `json:"currentPage"`
	PageSize    int64 `json:"pageSize"`
	TotalItems  int64 `json:"totalItems"`
	TotalPages  int64 `json:"totalPages"`
}
