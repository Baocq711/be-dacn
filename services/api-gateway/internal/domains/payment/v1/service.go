package v1

import "context"

type Service interface {
	GetPayment(context.Context, *GetPaymentInput) (*GetPaymentResult, error)
	GetPaymentByOrderId(context.Context, *GetPaymentByOrderIdInput) (*GetPaymentByOrderIdResult, error)
	GetPaymentByOrderIdForManagement(context.Context, *GetPaymentByOrderIdInput) (*GetPaymentByOrderIdResult, error)
	ListPayments(context.Context, *ListPaymentsInput) (*ListPaymentsResult, error)
	UpdatePaymentMethod(context.Context, *UpdatePaymentMethodInput) (*UpdatePaymentMethodResult, error)
	UpdatePaymentStatus(context.Context, *UpdatePaymentStatusInput) (*UpdatePaymentStatusResult, error)
	RetryPayment(context.Context, *RetryPaymentInput) (*RetryPaymentResult, error)
	RetryPaymentForManagement(context.Context, *RetryPaymentInput) (*RetryPaymentResult, error)
	CreatePaymentUrl(context.Context, *CreatePaymentUrlInput) (*CreatePaymentUrlResult, error)
	SoftDeletePayment(context.Context, *SoftDeletePaymentInput) (*SoftDeletePaymentResult, error)
	RestorePayment(context.Context, *RestorePaymentInput) (*RestorePaymentResult, error)
	RefundPayment(context.Context, *RefundPaymentInput) (*RefundPaymentResult, error)
	HandleVnpayIpn(context.Context, *VnpayIpnInput) (*VnpayIpnResult, error)
	HandleVnpayReturn(context.Context, *VnpayReturnInput) (*VnpayReturnResult, error)
}

type service struct{ client Client }
type ServiceDeps struct{ Client Client }

func NewService(deps ServiceDeps) Service { return &service{client: deps.Client} }
func (s *service) GetPayment(ctx context.Context, input *GetPaymentInput) (*GetPaymentResult, error) {
	return s.client.GetPayment(ctx, input)
}
func (s *service) GetPaymentByOrderId(ctx context.Context, input *GetPaymentByOrderIdInput) (*GetPaymentByOrderIdResult, error) {
	return s.client.GetPaymentByOrderId(ctx, input)
}
func (s *service) GetPaymentByOrderIdForManagement(ctx context.Context, input *GetPaymentByOrderIdInput) (*GetPaymentByOrderIdResult, error) {
	return s.client.GetPaymentByOrderIdForManagement(ctx, input)
}
func (s *service) ListPayments(ctx context.Context, input *ListPaymentsInput) (*ListPaymentsResult, error) {
	return s.client.ListPayments(ctx, input)
}
func (s *service) UpdatePaymentMethod(ctx context.Context, input *UpdatePaymentMethodInput) (*UpdatePaymentMethodResult, error) {
	return s.client.UpdatePaymentMethod(ctx, input)
}
func (s *service) UpdatePaymentStatus(ctx context.Context, input *UpdatePaymentStatusInput) (*UpdatePaymentStatusResult, error) {
	return s.client.UpdatePaymentStatus(ctx, input)
}
func (s *service) RetryPayment(ctx context.Context, input *RetryPaymentInput) (*RetryPaymentResult, error) {
	return s.client.RetryPayment(ctx, input)
}
func (s *service) RetryPaymentForManagement(ctx context.Context, input *RetryPaymentInput) (*RetryPaymentResult, error) {
	return s.client.RetryPaymentForManagement(ctx, input)
}
func (s *service) CreatePaymentUrl(ctx context.Context, input *CreatePaymentUrlInput) (*CreatePaymentUrlResult, error) {
	return s.client.CreatePaymentUrl(ctx, input)
}
func (s *service) SoftDeletePayment(ctx context.Context, input *SoftDeletePaymentInput) (*SoftDeletePaymentResult, error) {
	return s.client.SoftDeletePayment(ctx, input)
}
func (s *service) RestorePayment(ctx context.Context, input *RestorePaymentInput) (*RestorePaymentResult, error) {
	return s.client.RestorePayment(ctx, input)
}
func (s *service) RefundPayment(ctx context.Context, input *RefundPaymentInput) (*RefundPaymentResult, error) {
	return s.client.RefundPayment(ctx, input)
}
func (s *service) HandleVnpayIpn(ctx context.Context, input *VnpayIpnInput) (*VnpayIpnResult, error) {
	return s.client.HandleVnpayIpn(ctx, input)
}
func (s *service) HandleVnpayReturn(ctx context.Context, input *VnpayReturnInput) (*VnpayReturnResult, error) {
	return s.client.HandleVnpayReturn(ctx, input)
}
