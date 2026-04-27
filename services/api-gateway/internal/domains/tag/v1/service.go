package v1

import "context"

type Service interface {
	ListTags(context.Context, *ListTagsInput) (*ListTagsResult, error)
	CreateTag(context.Context, *CreateTagInput) (*CreateTagResult, error)
	GetTagById(context.Context, *GetTagByIdInput) (*GetTagByIdResult, error)
	GetTagBySlug(context.Context, *GetTagBySlugInput) (*GetTagBySlugResult, error)
	UpdateTag(context.Context, *UpdateTagInput) (*UpdateTagResult, error)
	DeleteTag(context.Context, *DeleteTagInput) error
	ListTagsByProductId(context.Context, *ListTagsByProductIdInput) (*ListTagsByProductIdResult, error)
	AddProductTag(context.Context, *ProductTagInput) error
	RemoveProductTag(context.Context, *ProductTagInput) error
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

func (s *service) ListTags(ctx context.Context, input *ListTagsInput) (*ListTagsResult, error) {
	return s.client.ListTags(ctx, input)
}

func (s *service) CreateTag(ctx context.Context, input *CreateTagInput) (*CreateTagResult, error) {
	return s.client.CreateTag(ctx, input)
}

func (s *service) GetTagById(ctx context.Context, input *GetTagByIdInput) (*GetTagByIdResult, error) {
	return s.client.GetTagById(ctx, input)
}

func (s *service) GetTagBySlug(ctx context.Context, input *GetTagBySlugInput) (*GetTagBySlugResult, error) {
	return s.client.GetTagBySlug(ctx, input)
}

func (s *service) UpdateTag(ctx context.Context, input *UpdateTagInput) (*UpdateTagResult, error) {
	return s.client.UpdateTag(ctx, input)
}

func (s *service) DeleteTag(ctx context.Context, input *DeleteTagInput) error {
	return s.client.DeleteTag(ctx, input)
}

func (s *service) ListTagsByProductId(ctx context.Context, input *ListTagsByProductIdInput) (*ListTagsByProductIdResult, error) {
	return s.client.ListTagsByProductId(ctx, input)
}

func (s *service) AddProductTag(ctx context.Context, input *ProductTagInput) error {
	return s.client.AddProductTag(ctx, input)
}

func (s *service) RemoveProductTag(ctx context.Context, input *ProductTagInput) error {
	return s.client.RemoveProductTag(ctx, input)
}
