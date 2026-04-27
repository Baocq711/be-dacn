package v1

import "context"

type Service interface {
	GetActiveFlashSales(context.Context, *GetActiveFlashSalesInput) (*GetActiveFlashSalesResult, error)
	ListFlashSales(context.Context, *ListFlashSalesInput) (*ListFlashSalesResult, error)
	CreateFlashSale(context.Context, *CreateFlashSaleInput) (*CreateFlashSaleResult, error)
	GetFlashSaleById(context.Context, *GetFlashSaleByIdInput) (*GetFlashSaleByIdResult, error)
	UpdateFlashSale(context.Context, *UpdateFlashSaleInput) (*UpdateFlashSaleResult, error)
	DeleteFlashSale(context.Context, *DeleteFlashSaleInput) error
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

func (s *service) GetActiveFlashSales(ctx context.Context, input *GetActiveFlashSalesInput) (*GetActiveFlashSalesResult, error) {
	return s.client.GetActiveFlashSales(ctx, input)
}

func (s *service) ListFlashSales(ctx context.Context, input *ListFlashSalesInput) (*ListFlashSalesResult, error) {
	return s.client.ListFlashSales(ctx, input)
}

func (s *service) CreateFlashSale(ctx context.Context, input *CreateFlashSaleInput) (*CreateFlashSaleResult, error) {
	return s.client.CreateFlashSale(ctx, input)
}

func (s *service) GetFlashSaleById(ctx context.Context, input *GetFlashSaleByIdInput) (*GetFlashSaleByIdResult, error) {
	return s.client.GetFlashSaleById(ctx, input)
}

func (s *service) UpdateFlashSale(ctx context.Context, input *UpdateFlashSaleInput) (*UpdateFlashSaleResult, error) {
	return s.client.UpdateFlashSale(ctx, input)
}

func (s *service) DeleteFlashSale(ctx context.Context, input *DeleteFlashSaleInput) error {
	return s.client.DeleteFlashSale(ctx, input)
}
