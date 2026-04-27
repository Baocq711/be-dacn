package v1

import "context"

type Service interface {
	ListVariantsByProductId(context.Context, *ListVariantsByProductIdInput) (*ListVariantsByProductIdResult, error)
	CreateVariant(context.Context, *CreateVariantInput) (*CreateVariantResult, error)
	GetVariantById(context.Context, *GetVariantByIdInput) (*GetVariantByIdResult, error)
	GetVariantBySku(context.Context, *GetVariantBySkuInput) (*GetVariantBySkuResult, error)
	UpdateVariant(context.Context, *UpdateVariantInput) (*UpdateVariantResult, error)
	DeleteVariant(context.Context, *DeleteVariantInput) error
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

func (s *service) ListVariantsByProductId(ctx context.Context, input *ListVariantsByProductIdInput) (*ListVariantsByProductIdResult, error) {
	return s.client.ListVariantsByProductId(ctx, input)
}

func (s *service) CreateVariant(ctx context.Context, input *CreateVariantInput) (*CreateVariantResult, error) {
	return s.client.CreateVariant(ctx, input)
}

func (s *service) GetVariantById(ctx context.Context, input *GetVariantByIdInput) (*GetVariantByIdResult, error) {
	return s.client.GetVariantById(ctx, input)
}

func (s *service) GetVariantBySku(ctx context.Context, input *GetVariantBySkuInput) (*GetVariantBySkuResult, error) {
	return s.client.GetVariantBySku(ctx, input)
}

func (s *service) UpdateVariant(ctx context.Context, input *UpdateVariantInput) (*UpdateVariantResult, error) {
	return s.client.UpdateVariant(ctx, input)
}

func (s *service) DeleteVariant(ctx context.Context, input *DeleteVariantInput) error {
	return s.client.DeleteVariant(ctx, input)
}
