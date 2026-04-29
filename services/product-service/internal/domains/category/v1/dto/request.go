package dto

import grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"

type CreateCategoryRequest struct {
	Name     string  `field:"name" validate:"required,min=1,max=255" mod:"trim"`
	Slug     *string `field:"slug" validate:"omitempty,slug,min=1,max=255" mod:"trim,slug"`
	ParentId *string `field:"parentId" validate:"omitempty,uuidv7" mod:"trim"`
}

type GetCategoryByIdRequest struct {
	CategoryId string `field:"categoryId" validate:"required,uuidv7" mod:"trim"`
}

type GetCategoryBySlugRequest struct {
	Slug string `field:"slug" validate:"required,slug,min=1,max=255" mod:"trim,slug"`
}

type ListCategoriesRequest struct {
	PaginationRequest *grpcDto.PaginationRequest `field:"paginationRequest"`
	OrderBy           *string                    `field:"orderBy" validate:"omitempty,oneof=created_at" mod:"trim"`
}

type UpdateCategoryRequest struct {
	CategoryId string  `field:"categoryId" validate:"required,uuidv7" mod:"trim"`
	Name       *string `field:"name" validate:"omitempty,min=1,max=255" mod:"trim"`
	Slug       *string `field:"slug" validate:"omitempty,slug,min=1,max=255" mod:"trim,slug"`
	ParentId   *string `field:"parentId" validate:"omitempty,uuidv7" mod:"trim"`
	IsActive   *bool   `field:"isActive" validate:"omitempty"`
}

type DeleteCategoryRequest struct {
	CategoryId string `field:"categoryId" validate:"required,uuidv7" mod:"trim"`
}
