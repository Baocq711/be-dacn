package dto

import grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"

type CreateCategoryRequest struct {
	Name     string  `validate:"required,min=1,max=255" mod:"trim"`
	Slug     *string `validate:"omitempty,slug,min=1,max=255" mod:"trim,slug"`
	ParentId *string `validate:"omitempty,uuidv7" mod:"trim"`
}

type GetCategoryByIdRequest struct {
	CategoryId string `validate:"required,uuidv7" mod:"trim"`
}

type GetCategoryBySlugRequest struct {
	Slug string `validate:"required,slug,min=1,max=255" mod:"trim,slug"`
}

type ListCategoriesRequest struct {
	PaginationRequest *grpcDto.PaginationRequest
	OrderBy           *string `validate:"omitempty,oneof=created_at" mod:"trim"`
}

type UpdateCategoryRequest struct {
	CategoryId string  `validate:"required,uuidv7" mod:"trim"`
	Name       *string `validate:"omitempty,min=1,max=255" mod:"trim"`
	Slug       *string `validate:"omitempty,slug,min=1,max=255" mod:"trim,slug"`
	ParentId   *string `validate:"omitempty,uuidv7" mod:"trim"`
	IsActive   *bool   `validate:"omitempty"`
}

type DeleteCategoryRequest struct {
	CategoryId string `validate:"required,uuidv7" mod:"trim"`
}
