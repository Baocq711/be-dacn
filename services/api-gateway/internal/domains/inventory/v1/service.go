package v1

import "context"

type Service interface {
	CheckStock(context.Context, *CheckStockInput) (*CheckStockResult, error)
	GetStockInfo(context.Context, *GetStockInfoInput) (*GetStockInfoResult, error)
	UpdateStock(context.Context, *UpdateStockInput) (*UpdateStockResult, error)
	SetLowStockThreshold(context.Context, *SetLowStockThresholdInput) (*SetLowStockThresholdResult, error)
	SetAllowPreOrder(context.Context, *SetAllowPreOrderInput) (*SetAllowPreOrderResult, error)
	ListLowStockVariants(context.Context, *ListLowStockVariantsInput) (*ListLowStockVariantsResult, error)
	GetStockMovements(context.Context, *GetStockMovementsInput) (*GetStockMovementsResult, error)
	ReserveStock(context.Context, *ReserveStockInput) error
	ReleaseStock(context.Context, *ReleaseStockInput) error
	DeductStock(context.Context, *DeductStockInput) error
	ReturnStock(context.Context, *ReturnStockInput) error
}

type service struct {
	client Client
}

type ServiceDeps struct {
	Client Client
}

func NewService(deps ServiceDeps) Service {
	return &service{
		client: deps.Client,
	}
}

func (s *service) CheckStock(ctx context.Context, input *CheckStockInput) (*CheckStockResult, error) {
	return s.client.CheckStock(ctx, input)
}

func (s *service) GetStockInfo(ctx context.Context, input *GetStockInfoInput) (*GetStockInfoResult, error) {
	return s.client.GetStockInfo(ctx, input)
}

func (s *service) UpdateStock(ctx context.Context, input *UpdateStockInput) (*UpdateStockResult, error) {
	return s.client.UpdateStock(ctx, input)
}

func (s *service) SetLowStockThreshold(ctx context.Context, input *SetLowStockThresholdInput) (*SetLowStockThresholdResult, error) {
	return s.client.SetLowStockThreshold(ctx, input)
}

func (s *service) SetAllowPreOrder(ctx context.Context, input *SetAllowPreOrderInput) (*SetAllowPreOrderResult, error) {
	return s.client.SetAllowPreOrder(ctx, input)
}

func (s *service) ListLowStockVariants(ctx context.Context, input *ListLowStockVariantsInput) (*ListLowStockVariantsResult, error) {
	return s.client.ListLowStockVariants(ctx, input)
}

func (s *service) GetStockMovements(ctx context.Context, input *GetStockMovementsInput) (*GetStockMovementsResult, error) {
	return s.client.GetStockMovements(ctx, input)
}

func (s *service) ReserveStock(ctx context.Context, input *ReserveStockInput) error {
	return s.client.ReserveStock(ctx, input)
}

func (s *service) ReleaseStock(ctx context.Context, input *ReleaseStockInput) error {
	return s.client.ReleaseStock(ctx, input)
}

func (s *service) DeductStock(ctx context.Context, input *DeductStockInput) error {
	return s.client.DeductStock(ctx, input)
}

func (s *service) ReturnStock(ctx context.Context, input *ReturnStockInput) error {
	return s.client.ReturnStock(ctx, input)
}
