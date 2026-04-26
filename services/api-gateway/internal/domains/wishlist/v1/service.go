package v1

import "context"

type Service interface {
	GetWishlist(ctx context.Context, input *GetWishlistInput) (*GetWishlistResult, error)
	AddToWishlist(ctx context.Context, input *AddToWishlistInput) error
	RemoveFromWishlist(ctx context.Context, input *RemoveFromWishlistInput) error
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

func (s *service) GetWishlist(ctx context.Context, input *GetWishlistInput) (*GetWishlistResult, error) {
	return s.client.GetWishlist(ctx, input)
}

func (s *service) AddToWishlist(ctx context.Context, input *AddToWishlistInput) error {
	return s.client.AddToWishlist(ctx, input)
}

func (s *service) RemoveFromWishlist(ctx context.Context, input *RemoveFromWishlistInput) error {
	return s.client.RemoveFromWishlist(ctx, input)
}
