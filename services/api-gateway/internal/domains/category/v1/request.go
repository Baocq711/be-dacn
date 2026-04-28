package v1

import "github.com/Baocq711/be-dacn/shared/pkg/http/dto"

type ListCategoriesQuery struct {
	*dto.PaginationRequest
	OrderBy *string `form:"orderBy" validate:"omitempty,oneof=created_at"`
}

type ListCategoriesRequest struct {
	Query ListCategoriesQuery
}

type CreateCategoryBody struct {
	Name     string  `json:"name" validate:"required,min=1,max=255"`
	Slug     *string `json:"slug,omitempty" validate:"omitempty,slug,min=1,max=255"`
	ParentId *string `json:"parentId,omitempty" validate:"omitempty,uuidv7"`
}

type CreateCategoryRequest struct {
	Body CreateCategoryBody
}

type GetCategoryByIdUri struct {
	CategoryId string `uri:"categoryId" validate:"required,uuidv7"`
}

type GetCategoryByIdRequest struct {
	Uri GetCategoryByIdUri
}

type GetCategoryBySlugUri struct {
	Slug string `uri:"slug" validate:"required,slug,min=1,max=255"`
}

type GetCategoryBySlugRequest struct {
	Uri GetCategoryBySlugUri
}

type UpdateCategoryUri struct {
	CategoryId string `uri:"categoryId" validate:"required,uuidv7"`
}

type UpdateCategoryBody struct {
	Name     *string `json:"name,omitempty" validate:"omitempty,min=1,max=255"`
	Slug     *string `json:"slug,omitempty" validate:"omitempty,slug,min=1,max=255"`
	ParentId *string `json:"parentId,omitempty" validate:"omitempty,uuidv7"`
	IsActive *bool   `json:"isActive,omitempty" validate:"omitempty"`
}

type UpdateCategoryRequest struct {
	Uri  UpdateCategoryUri
	Body UpdateCategoryBody
}

type DeleteCategoryUri struct {
	CategoryId string `uri:"categoryId" validate:"required,uuidv7"`
}

type DeleteCategoryRequest struct {
	Uri DeleteCategoryUri
}
