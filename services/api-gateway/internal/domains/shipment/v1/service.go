package v1

import "context"

type Service interface {
	GetShipment(context.Context, *GetShipmentInput) (*GetShipmentResult, error)
	GetShipmentByOrderId(context.Context, *GetShipmentByOrderIdInput) (*GetShipmentByOrderIdResult, error)
	GetShipmentByOrderIdForManagement(context.Context, *GetShipmentByOrderIdInput) (*GetShipmentByOrderIdResult, error)
	GetShipmentByTrackingNumber(context.Context, *GetShipmentByTrackingNumberInput) (*GetShipmentByTrackingNumberResult, error)
	ListShipments(context.Context, *ListShipmentsInput) (*ListShipmentsResult, error)
	UpdateShipmentStatus(context.Context, *UpdateShipmentStatusInput) (*UpdateShipmentStatusResult, error)
	UpdateTrackingInfo(context.Context, *UpdateTrackingInfoInput) (*UpdateTrackingInfoResult, error)
	SoftDeleteShipment(context.Context, *SoftDeleteShipmentInput) (*SoftDeleteShipmentResult, error)
	RestoreShipment(context.Context, *RestoreShipmentInput) (*RestoreShipmentResult, error)
}

type service struct{ client Client }
type ServiceDeps struct{ Client Client }

func NewService(deps ServiceDeps) Service { return &service{client: deps.Client} }
func (s *service) GetShipment(ctx context.Context, input *GetShipmentInput) (*GetShipmentResult, error) {
	return s.client.GetShipment(ctx, input)
}
func (s *service) GetShipmentByOrderId(ctx context.Context, input *GetShipmentByOrderIdInput) (*GetShipmentByOrderIdResult, error) {
	return s.client.GetShipmentByOrderId(ctx, input)
}
func (s *service) GetShipmentByOrderIdForManagement(ctx context.Context, input *GetShipmentByOrderIdInput) (*GetShipmentByOrderIdResult, error) {
	return s.client.GetShipmentByOrderIdForManagement(ctx, input)
}
func (s *service) GetShipmentByTrackingNumber(ctx context.Context, input *GetShipmentByTrackingNumberInput) (*GetShipmentByTrackingNumberResult, error) {
	return s.client.GetShipmentByTrackingNumber(ctx, input)
}
func (s *service) ListShipments(ctx context.Context, input *ListShipmentsInput) (*ListShipmentsResult, error) {
	return s.client.ListShipments(ctx, input)
}
func (s *service) UpdateShipmentStatus(ctx context.Context, input *UpdateShipmentStatusInput) (*UpdateShipmentStatusResult, error) {
	return s.client.UpdateShipmentStatus(ctx, input)
}
func (s *service) UpdateTrackingInfo(ctx context.Context, input *UpdateTrackingInfoInput) (*UpdateTrackingInfoResult, error) {
	return s.client.UpdateTrackingInfo(ctx, input)
}
func (s *service) SoftDeleteShipment(ctx context.Context, input *SoftDeleteShipmentInput) (*SoftDeleteShipmentResult, error) {
	return s.client.SoftDeleteShipment(ctx, input)
}
func (s *service) RestoreShipment(ctx context.Context, input *RestoreShipmentInput) (*RestoreShipmentResult, error) {
	return s.client.RestoreShipment(ctx, input)
}
