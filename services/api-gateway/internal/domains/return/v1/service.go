package v1

import "context"

type Service interface {
	CreateReturnRequest(ctx context.Context, input *CreateReturnRequestInput, userId string) (*CreateReturnRequestResult, error)
	GetReturnRequestById(ctx context.Context, input *GetReturnRequestByIdInput) (*GetReturnRequestByIdResult, error)
	ListMyReturnRequests(ctx context.Context, input *ListReturnRequestsInput) (*ListReturnRequestsResult, error)
	CancelReturnRequest(ctx context.Context, input *CancelReturnInput) error
	ListReturnRequestsForAdmin(ctx context.Context, input *ListReturnRequestsInput) (*ListReturnRequestsResult, error)
	ApproveReturnRequest(ctx context.Context, input *AdminActionInput) (*GetReturnRequestByIdResult, error)
	RejectReturnRequest(ctx context.Context, input *AdminActionInput) (*GetReturnRequestByIdResult, error)
	ConfirmReturnReceived(ctx context.Context, input *AdminActionInput) (*GetReturnRequestByIdResult, error)
	ProcessRefund(ctx context.Context, input *AdminActionInput) (*GetReturnRequestByIdResult, error)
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

func (s *service) CreateReturnRequest(ctx context.Context, input *CreateReturnRequestInput, userId string) (*CreateReturnRequestResult, error) {
	return s.client.CreateReturnRequest(ctx, input, userId)
}

func (s *service) GetReturnRequestById(ctx context.Context, input *GetReturnRequestByIdInput) (*GetReturnRequestByIdResult, error) {
	return s.client.GetReturnRequestById(ctx, input)
}

func (s *service) ListMyReturnRequests(ctx context.Context, input *ListReturnRequestsInput) (*ListReturnRequestsResult, error) {
	return s.client.ListMyReturnRequests(ctx, input)
}

func (s *service) CancelReturnRequest(ctx context.Context, input *CancelReturnInput) error {
	return s.client.CancelReturnRequest(ctx, input)
}

func (s *service) ListReturnRequestsForAdmin(ctx context.Context, input *ListReturnRequestsInput) (*ListReturnRequestsResult, error) {
	return s.client.ListReturnRequestsForAdmin(ctx, input)
}

func (s *service) ApproveReturnRequest(ctx context.Context, input *AdminActionInput) (*GetReturnRequestByIdResult, error) {
	return s.client.ApproveReturnRequest(ctx, input)
}

func (s *service) RejectReturnRequest(ctx context.Context, input *AdminActionInput) (*GetReturnRequestByIdResult, error) {
	return s.client.RejectReturnRequest(ctx, input)
}

func (s *service) ConfirmReturnReceived(ctx context.Context, input *AdminActionInput) (*GetReturnRequestByIdResult, error) {
	return s.client.ConfirmReturnReceived(ctx, input)
}

func (s *service) ProcessRefund(ctx context.Context, input *AdminActionInput) (*GetReturnRequestByIdResult, error) {
	return s.client.ProcessRefund(ctx, input)
}
