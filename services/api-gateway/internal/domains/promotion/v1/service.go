package v1

import "context"

type Service interface {
	GetActivePromotions(context.Context, *GetActivePromotionsInput) (*GetActivePromotionsResult, error)
	ValidatePromotion(context.Context, *ValidatePromotionInput) (*ValidatePromotionResult, error)
	ListPromotions(context.Context, *ListPromotionsInput) (*ListPromotionsResult, error)
	CreatePromotion(context.Context, *CreatePromotionInput) (*CreatePromotionResult, error)
	GetPromotionById(context.Context, *GetPromotionByIdInput) (*GetPromotionByIdResult, error)
	UpdatePromotion(context.Context, *UpdatePromotionInput) (*UpdatePromotionResult, error)
	DeletePromotion(context.Context, *DeletePromotionInput) error
	GetPromotionUsageStats(context.Context, *GetPromotionUsageStatsInput) (*GetPromotionUsageStatsResult, error)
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

func (s *service) GetActivePromotions(ctx context.Context, input *GetActivePromotionsInput) (*GetActivePromotionsResult, error) {
	return s.client.GetActivePromotions(ctx, input)
}

func (s *service) ValidatePromotion(ctx context.Context, input *ValidatePromotionInput) (*ValidatePromotionResult, error) {
	return s.client.ValidatePromotion(ctx, input)
}

func (s *service) ListPromotions(ctx context.Context, input *ListPromotionsInput) (*ListPromotionsResult, error) {
	return s.client.ListPromotions(ctx, input)
}

func (s *service) CreatePromotion(ctx context.Context, input *CreatePromotionInput) (*CreatePromotionResult, error) {
	return s.client.CreatePromotion(ctx, input)
}

func (s *service) GetPromotionById(ctx context.Context, input *GetPromotionByIdInput) (*GetPromotionByIdResult, error) {
	return s.client.GetPromotionById(ctx, input)
}

func (s *service) UpdatePromotion(ctx context.Context, input *UpdatePromotionInput) (*UpdatePromotionResult, error) {
	return s.client.UpdatePromotion(ctx, input)
}

func (s *service) DeletePromotion(ctx context.Context, input *DeletePromotionInput) error {
	return s.client.DeletePromotion(ctx, input)
}

func (s *service) GetPromotionUsageStats(ctx context.Context, input *GetPromotionUsageStatsInput) (*GetPromotionUsageStatsResult, error) {
	return s.client.GetPromotionUsageStats(ctx, input)
}
