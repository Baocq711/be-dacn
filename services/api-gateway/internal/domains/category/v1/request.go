package v1

import "github.com/Baocq711/be-dacn/shared/pkg/http/dto"

type ListCategoriesQuery struct {
	*dto.PaginationRequest
	OrderBy *string `form:"orderBy" validate:"omitempty,oneof=created_at updated_at name slug"`
}

type CreateCategoryRequest struct {
	Name     string  `json:"name" validate:"required,min=1,max=255"`
	Slug     *string `json:"slug,omitempty" validate:"omitempty,slug,min=1,max=255"`
	ParentId *string `json:"parentId,omitempty" validate:"omitempty,uuidv7"`
}

type GetCategoryByIdUri struct {
	CategoryId string `uri:"categoryId" validate:"required,uuidv7"`
}

type GetCategoryBySlugUri struct {
	Slug string `uri:"slug" validate:"required,slug,min=1,max=255"`
}

type UpdateCategoryUri struct {
	CategoryId string `uri:"categoryId" validate:"required,uuidv7"`
}

type UpdateCategoryRequest struct {
	Name     *string `json:"name,omitempty" validate:"omitempty,min=1,max=255"`
	Slug     *string `json:"slug,omitempty" validate:"omitempty,slug,min=1,max=255"`
	ParentId *string `json:"parentId,omitempty" validate:"omitempty,uuidv7"`
	IsActive *bool   `json:"isActive,omitempty" validate:"omitempty"`
}

type UpdateCategoryMapperRequest struct {
	CategoryId string
	Request    UpdateCategoryRequest
}

type DeleteCategoryUri struct {
	CategoryId string `uri:"categoryId" validate:"required,uuidv7"`
}
