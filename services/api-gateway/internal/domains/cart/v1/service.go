package v1

import "context"

type Service interface {
	AddToCart(context.Context, *AddToCartInput) (*AddToCartResult, error)
	GetCart(context.Context, *GetCartInput) (*GetCartResult, error)
	GetAllCarts(context.Context, *GetAllCartsInput) (*GetAllCartsResult, error)
	UpdateCartItem(context.Context, *UpdateCartItemInput) (*UpdateCartItemResult, error)
	RemoveFromCart(context.Context, *RemoveFromCartInput) error
	ClearCart(context.Context, *ClearCartInput) error
}

type service struct{ client Client }

type ServiceDeps struct{ Client Client }

func NewService(deps ServiceDeps) Service { return &service{client: deps.Client} }

func (s *service) AddToCart(ctx context.Context, input *AddToCartInput) (*AddToCartResult, error) {
	return s.client.AddToCart(ctx, input)
}
func (s *service) GetCart(ctx context.Context, input *GetCartInput) (*GetCartResult, error) {
	return s.client.GetCart(ctx, input)
}
func (s *service) GetAllCarts(ctx context.Context, input *GetAllCartsInput) (*GetAllCartsResult, error) {
	return s.client.GetAllCarts(ctx, input)
}
func (s *service) UpdateCartItem(ctx context.Context, input *UpdateCartItemInput) (*UpdateCartItemResult, error) {
	return s.client.UpdateCartItem(ctx, input)
}
func (s *service) RemoveFromCart(ctx context.Context, input *RemoveFromCartInput) error {
	return s.client.RemoveFromCart(ctx, input)
}
func (s *service) ClearCart(ctx context.Context, input *ClearCartInput) error {
	return s.client.ClearCart(ctx, input)
}
