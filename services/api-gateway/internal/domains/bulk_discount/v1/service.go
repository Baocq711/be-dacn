package v1

import "context"

type Service interface {
	GetBulkDiscountTiersForProduct(context.Context, *GetBulkDiscountTiersForProductInput) (*GetBulkDiscountTiersForProductResult, error)
	ListBulkDiscountTiers(context.Context, *ListBulkDiscountTiersInput) (*ListBulkDiscountTiersResult, error)
	CreateBulkDiscountTier(context.Context, *CreateBulkDiscountTierInput) (*CreateBulkDiscountTierResult, error)
	GetBulkDiscountTierById(context.Context, *GetBulkDiscountTierByIdInput) (*GetBulkDiscountTierByIdResult, error)
	UpdateBulkDiscountTier(context.Context, *UpdateBulkDiscountTierInput) (*UpdateBulkDiscountTierResult, error)
	DeleteBulkDiscountTier(context.Context, *DeleteBulkDiscountTierInput) error
}

type ServiceDeps struct {
	Client Client
}

type service struct {
	client Client
}

func NewService(deps ServiceDeps) Service {
	return &service{client: deps.Client}
}

func (s *service) GetBulkDiscountTiersForProduct(ctx context.Context, input *GetBulkDiscountTiersForProductInput) (*GetBulkDiscountTiersForProductResult, error) {
	return s.client.GetBulkDiscountTiersForProduct(ctx, input)
}

func (s *service) ListBulkDiscountTiers(ctx context.Context, input *ListBulkDiscountTiersInput) (*ListBulkDiscountTiersResult, error) {
	return s.client.ListBulkDiscountTiers(ctx, input)
}

func (s *service) CreateBulkDiscountTier(ctx context.Context, input *CreateBulkDiscountTierInput) (*CreateBulkDiscountTierResult, error) {
	return s.client.CreateBulkDiscountTier(ctx, input)
}

func (s *service) GetBulkDiscountTierById(ctx context.Context, input *GetBulkDiscountTierByIdInput) (*GetBulkDiscountTierByIdResult, error) {
	return s.client.GetBulkDiscountTierById(ctx, input)
}

func (s *service) UpdateBulkDiscountTier(ctx context.Context, input *UpdateBulkDiscountTierInput) (*UpdateBulkDiscountTierResult, error) {
	return s.client.UpdateBulkDiscountTier(ctx, input)
}

func (s *service) DeleteBulkDiscountTier(ctx context.Context, input *DeleteBulkDiscountTierInput) error {
	return s.client.DeleteBulkDiscountTier(ctx, input)
}
