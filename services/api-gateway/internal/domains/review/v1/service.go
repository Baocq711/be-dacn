package v1

import "context"

type Service interface {
	CreateReview(context.Context, *CreateReviewInput) (*CreateReviewResult, error)
	GetReviewById(context.Context, *GetReviewByIdInput) (*GetReviewByIdResult, error)
	ListReviewsByProductId(context.Context, *ListReviewsByProductIdInput) (*ListReviewsByProductIdResult, error)
	GetProductRatingStats(context.Context, *GetProductRatingStatsInput) (*GetProductRatingStatsResult, error)
	DeleteMyReview(context.Context, *DeleteReviewInput) error
	ListReviews(context.Context, *ListReviewsInput) (*ListReviewsResult, error)
	ModerateReview(context.Context, *ModerateReviewInput) (*ModerateReviewResult, error)
	DeleteReview(context.Context, *DeleteReviewInput) error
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

func (s *service) CreateReview(ctx context.Context, input *CreateReviewInput) (*CreateReviewResult, error) {
	return s.client.CreateReview(ctx, input)
}

func (s *service) GetReviewById(ctx context.Context, input *GetReviewByIdInput) (*GetReviewByIdResult, error) {
	return s.client.GetReviewById(ctx, input)
}

func (s *service) ListReviewsByProductId(ctx context.Context, input *ListReviewsByProductIdInput) (*ListReviewsByProductIdResult, error) {
	return s.client.ListReviewsByProductId(ctx, input)
}

func (s *service) GetProductRatingStats(ctx context.Context, input *GetProductRatingStatsInput) (*GetProductRatingStatsResult, error) {
	return s.client.GetProductRatingStats(ctx, input)
}

func (s *service) DeleteMyReview(ctx context.Context, input *DeleteReviewInput) error {
	return s.client.DeleteMyReview(ctx, input)
}

func (s *service) ListReviews(ctx context.Context, input *ListReviewsInput) (*ListReviewsResult, error) {
	return s.client.ListReviews(ctx, input)
}

func (s *service) ModerateReview(ctx context.Context, input *ModerateReviewInput) (*ModerateReviewResult, error) {
	return s.client.ModerateReview(ctx, input)
}

func (s *service) DeleteReview(ctx context.Context, input *DeleteReviewInput) error {
	return s.client.DeleteReview(ctx, input)
}
