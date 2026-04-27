package v1

import "context"

type Service interface {
	ListCategories(context.Context, *ListCategoriesInput) (*ListCategoriesResult, error)
	CreateCategory(context.Context, *CreateCategoryInput) (*CreateCategoryResult, error)
	GetCategoryById(context.Context, *GetCategoryByIdInput) (*GetCategoryByIdResult, error)
	GetCategoryBySlug(context.Context, *GetCategoryBySlugInput) (*GetCategoryBySlugResult, error)
	UpdateCategory(context.Context, *UpdateCategoryInput) (*UpdateCategoryResult, error)
	DeleteCategory(context.Context, *DeleteCategoryInput) error
}

type ServiceDeps struct {
	Client Client
}

type service struct {
	client Client
}

func NewService(deps ServiceDeps) Service {
	return &service{
		client: deps.Client,
	}
}

func (s *service) ListCategories(ctx context.Context, input *ListCategoriesInput) (*ListCategoriesResult, error) {
	return s.client.ListCategories(ctx, input)
}

func (s *service) CreateCategory(ctx context.Context, input *CreateCategoryInput) (*CreateCategoryResult, error) {
	return s.client.CreateCategory(ctx, input)
}

func (s *service) GetCategoryById(ctx context.Context, input *GetCategoryByIdInput) (*GetCategoryByIdResult, error) {
	return s.client.GetCategoryById(ctx, input)
}

func (s *service) GetCategoryBySlug(ctx context.Context, input *GetCategoryBySlugInput) (*GetCategoryBySlugResult, error) {
	return s.client.GetCategoryBySlug(ctx, input)
}

func (s *service) UpdateCategory(ctx context.Context, input *UpdateCategoryInput) (*UpdateCategoryResult, error) {
	return s.client.UpdateCategory(ctx, input)
}

func (s *service) DeleteCategory(ctx context.Context, input *DeleteCategoryInput) error {
	return s.client.DeleteCategory(ctx, input)
}
