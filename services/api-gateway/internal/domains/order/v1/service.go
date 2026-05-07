package v1

import "context"

type Service interface {
	CreateOrder(context.Context, *CreateOrderInput) (*CreateOrderResult, error)
	CreateExchangeOrder(context.Context, *CreateExchangeOrderInput) (*CreateExchangeOrderResult, error)
	CreateReturnOrder(context.Context, *CreateReturnOrderInput) (*CreateReturnOrderResult, error)
	GetOrder(context.Context, *GetOrderInput) (*GetOrderResult, error)
	GetOrderForManagement(context.Context, *GetOrderInput) (*GetOrderResult, error)
	GetOrderRelationsByOrderId(context.Context, *GetOrderRelationsByOrderIdInput) (*GetOrderRelationsByOrderIdResult, error)
	GetOrderRelationsByOrderIdForManagement(context.Context, *GetOrderRelationsByOrderIdInput) (*GetOrderRelationsByOrderIdResult, error)
	ListMyOrders(context.Context, *ListMyOrdersInput) (*ListMyOrdersResult, error)
	CancelOrder(context.Context, *CancelOrderInput) (*CancelOrderResult, error)
	ListOrders(context.Context, *ListOrdersInput) (*ListOrdersResult, error)
	UpdateOrderStatus(context.Context, *UpdateOrderStatusInput) (*UpdateOrderStatusResult, error)
	SoftDeleteOrder(context.Context, *SoftDeleteOrderInput) (*SoftDeleteOrderResult, error)
	RestoreOrder(context.Context, *RestoreOrderInput) (*RestoreOrderResult, error)
}

type service struct{ client Client }

type ServiceDeps struct{ Client Client }

func NewService(deps ServiceDeps) Service { return &service{client: deps.Client} }
func (s *service) CreateOrder(ctx context.Context, input *CreateOrderInput) (*CreateOrderResult, error) {
	return s.client.CreateOrder(ctx, input)
}
func (s *service) CreateExchangeOrder(ctx context.Context, input *CreateExchangeOrderInput) (*CreateExchangeOrderResult, error) {
	return s.client.CreateExchangeOrder(ctx, input)
}
func (s *service) CreateReturnOrder(ctx context.Context, input *CreateReturnOrderInput) (*CreateReturnOrderResult, error) {
	return s.client.CreateReturnOrder(ctx, input)
}
func (s *service) GetOrder(ctx context.Context, input *GetOrderInput) (*GetOrderResult, error) {
	return s.client.GetOrder(ctx, input)
}
func (s *service) GetOrderForManagement(ctx context.Context, input *GetOrderInput) (*GetOrderResult, error) {
	return s.client.GetOrderForManagement(ctx, input)
}
func (s *service) GetOrderRelationsByOrderId(ctx context.Context, input *GetOrderRelationsByOrderIdInput) (*GetOrderRelationsByOrderIdResult, error) {
	return s.client.GetOrderRelationsByOrderId(ctx, input)
}
func (s *service) GetOrderRelationsByOrderIdForManagement(ctx context.Context, input *GetOrderRelationsByOrderIdInput) (*GetOrderRelationsByOrderIdResult, error) {
	return s.client.GetOrderRelationsByOrderIdForManagement(ctx, input)
}
func (s *service) ListMyOrders(ctx context.Context, input *ListMyOrdersInput) (*ListMyOrdersResult, error) {
	return s.client.ListMyOrders(ctx, input)
}
func (s *service) CancelOrder(ctx context.Context, input *CancelOrderInput) (*CancelOrderResult, error) {
	return s.client.CancelOrder(ctx, input)
}
func (s *service) ListOrders(ctx context.Context, input *ListOrdersInput) (*ListOrdersResult, error) {
	return s.client.ListOrders(ctx, input)
}
func (s *service) UpdateOrderStatus(ctx context.Context, input *UpdateOrderStatusInput) (*UpdateOrderStatusResult, error) {
	return s.client.UpdateOrderStatus(ctx, input)
}
func (s *service) SoftDeleteOrder(ctx context.Context, input *SoftDeleteOrderInput) (*SoftDeleteOrderResult, error) {
	return s.client.SoftDeleteOrder(ctx, input)
}
func (s *service) RestoreOrder(ctx context.Context, input *RestoreOrderInput) (*RestoreOrderResult, error) {
	return s.client.RestoreOrder(ctx, input)
}
