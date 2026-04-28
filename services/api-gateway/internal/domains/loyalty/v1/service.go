package v1

import "context"

type Service interface {
	GetPointsBalance(context.Context, *GetPointsBalanceInput) (*GetPointsBalanceResult, error)
	GetPointHistory(context.Context, *GetPointHistoryInput) (*GetPointHistoryResult, error)
	EarnPoints(context.Context, *EarnPointsInput) (*EarnPointsResult, error)
	RedeemPoints(context.Context, *RedeemPointsInput) (*RedeemPointsResult, error)
	RefundPoints(context.Context, *RefundPointsInput) (*RefundPointsResult, error)
	AdjustPoints(context.Context, *AdjustPointsInput) (*AdjustPointsResult, error)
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

func (s *service) GetPointsBalance(ctx context.Context, input *GetPointsBalanceInput) (*GetPointsBalanceResult, error) {
	return s.client.GetPointsBalance(ctx, input)
}

func (s *service) GetPointHistory(ctx context.Context, input *GetPointHistoryInput) (*GetPointHistoryResult, error) {
	return s.client.GetPointHistory(ctx, input)
}

func (s *service) EarnPoints(ctx context.Context, input *EarnPointsInput) (*EarnPointsResult, error) {
	return s.client.EarnPoints(ctx, input)
}

func (s *service) RedeemPoints(ctx context.Context, input *RedeemPointsInput) (*RedeemPointsResult, error) {
	return s.client.RedeemPoints(ctx, input)
}

func (s *service) RefundPoints(ctx context.Context, input *RefundPointsInput) (*RefundPointsResult, error) {
	return s.client.RefundPoints(ctx, input)
}

func (s *service) AdjustPoints(ctx context.Context, input *AdjustPointsInput) (*AdjustPointsResult, error) {
	return s.client.AdjustPoints(ctx, input)
}
