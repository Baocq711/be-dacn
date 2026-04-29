package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/dto"
	"github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

const (
	defaultPage  int64 = 1
	defaultLimit int64 = 10
)

type ServiceDeps struct {
	Repository Repository
	Grpc       *grpc.Error
}

type Service interface {
	GetShipment(context.Context, *dto.GetShipmentInput) (*dto.GetShipmentResponse, error)
	GetShipmentByOrderId(context.Context, *dto.GetShipmentByOrderIdInput) (*dto.GetShipmentByOrderIdResponse, error)
	GetShipmentByTrackingNumber(context.Context, *dto.GetShipmentByTrackingNumberInput) (*dto.GetShipmentByTrackingNumberResponse, error)
	ListShipments(context.Context, *dto.ListShipmentsInput) (*dto.ListShipmentsResponse, error)
	UpdateShipmentStatus(context.Context, *dto.UpdateShipmentStatusInput) (*dto.UpdateShipmentStatusResponse, error)
	UpdateTrackingInfo(context.Context, *dto.UpdateTrackingInfoInput) (*dto.UpdateTrackingInfoResponse, error)
	SoftDeleteShipment(context.Context, *dto.SoftDeleteShipmentInput) (*dto.SoftDeleteShipmentResponse, error)
	RestoreShipment(context.Context, *dto.RestoreShipmentInput) (*dto.RestoreShipmentResponse, error)
}

type service struct {
	repository Repository
	grpc       *grpc.Error
}

func NewService(deps ServiceDeps) Service {
	return &service{repository: deps.Repository, grpc: deps.Grpc}
}

func (s *service) GetShipment(ctx context.Context, input *dto.GetShipmentInput) (*dto.GetShipmentResponse, error) {
	if input.ShipmentId == uuid.Nil {
		return nil, s.grpc.InvalidArgument("ShipmentId không hợp lệ")
	}

	shipment, err := s.repository.GetShipmentById(ctx, &dto.GetShipmentByIdParams{
		ShipmentId:     input.ShipmentId,
		IncludeDeleted: boolValue(input.IncludeDeleted),
	})
	if err != nil {
		return nil, s.mapShipmentError(err)
	}

	return &dto.GetShipmentResponse{Shipment: shipment}, nil
}

func (s *service) GetShipmentByOrderId(ctx context.Context, input *dto.GetShipmentByOrderIdInput) (*dto.GetShipmentByOrderIdResponse, error) {
	if input.OrderId == uuid.Nil {
		return nil, s.grpc.InvalidArgument("OrderId không hợp lệ")
	}

	shipment, err := s.repository.GetShipmentByOrderId(ctx, &dto.GetShipmentByOrderIdParams{
		OrderId:        input.OrderId,
		IncludeDeleted: boolValue(input.IncludeDeleted),
	})
	if err != nil {
		return nil, s.mapShipmentError(err)
	}

	return &dto.GetShipmentByOrderIdResponse{Shipment: shipment}, nil
}

func (s *service) GetShipmentByTrackingNumber(ctx context.Context, input *dto.GetShipmentByTrackingNumberInput) (*dto.GetShipmentByTrackingNumberResponse, error) {
	if input.TrackingNumber == "" {
		return nil, s.grpc.InvalidArgument("TrackingNumber không hợp lệ")
	}

	shipment, err := s.repository.GetShipmentByTrackingNumber(ctx, &dto.GetShipmentByTrackingNumberParams{
		TrackingNumber: &input.TrackingNumber,
		IncludeDeleted: boolValue(input.IncludeDeleted),
	})
	if err != nil {
		return nil, s.mapShipmentError(err)
	}

	return &dto.GetShipmentByTrackingNumberResponse{Shipment: shipment}, nil
}

func (s *service) ListShipments(ctx context.Context, input *dto.ListShipmentsInput) (*dto.ListShipmentsResponse, error) {
	page, limit, offset, order := resolvePagination(input.PaginationRequest)
	orderBy := stringValue(input.OrderBy, "created_at")
	includeDeleted := boolValue(input.IncludeDeleted)

	params := &dto.ListShipmentsParams{
		IncludeDeleted: includeDeleted,
		OrderId:        input.OrderId,
		Status:         input.Status,
		Carrier:        input.Carrier,
		OrderBy:        orderBy,
		Order:          order,
		Offset:         offset,
		Limit:          limit,
	}

	shipments, err := s.repository.ListShipments(ctx, params)
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh sách vận chuyển")
	}

	total, err := s.repository.CountShipments(ctx, &dto.CountShipmentsParams{
		IncludeDeleted: includeDeleted,
		OrderId:        input.OrderId,
		Status:         input.Status,
		Carrier:        input.Carrier,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi đếm vận chuyển")
	}

	return &dto.ListShipmentsResponse{
		Shipments:          shipments,
		PaginationResponse: pagination(page, limit, total),
	}, nil
}

func (s *service) UpdateShipmentStatus(ctx context.Context, input *dto.UpdateShipmentStatusInput) (*dto.UpdateShipmentStatusResponse, error) {
	if input.ShipmentId == uuid.Nil {
		return nil, s.grpc.InvalidArgument("ShipmentId không hợp lệ")
	}
	if input.Status == enum.ShipmentStatus_UNSPECIFIED {
		return nil, s.grpc.InvalidArgument("Trạng thái vận chuyển không hợp lệ")
	}

	shipment, err := s.repository.UpdateShipmentStatusById(ctx, &dto.UpdateShipmentStatusByIdParams{
		ShipmentId:     input.ShipmentId,
		Status:         input.Status,
		Carrier:        input.Carrier,
		TrackingNumber: input.TrackingNumber,
	})
	if err != nil {
		return nil, s.mapShipmentError(err)
	}

	return &dto.UpdateShipmentStatusResponse{Shipment: shipment}, nil
}

func (s *service) UpdateTrackingInfo(ctx context.Context, input *dto.UpdateTrackingInfoInput) (*dto.UpdateTrackingInfoResponse, error) {
	if input.ShipmentId == uuid.Nil {
		return nil, s.grpc.InvalidArgument("ShipmentId không hợp lệ")
	}
	if input.Carrier == "" || input.TrackingNumber == "" {
		return nil, s.grpc.InvalidArgument("Carrier và tracking number không được rỗng")
	}

	shipment, err := s.repository.UpdateTrackingInfoById(ctx, &dto.UpdateTrackingInfoByIdParams{
		ShipmentId:     input.ShipmentId,
		Carrier:        &input.Carrier,
		TrackingNumber: &input.TrackingNumber,
	})
	if err != nil {
		return nil, s.mapShipmentError(err)
	}

	return &dto.UpdateTrackingInfoResponse{Shipment: shipment}, nil
}

func (s *service) SoftDeleteShipment(ctx context.Context, input *dto.SoftDeleteShipmentInput) (*dto.SoftDeleteShipmentResponse, error) {
	if input.ShipmentId == uuid.Nil {
		return nil, s.grpc.InvalidArgument("ShipmentId không hợp lệ")
	}

	shipment, err := s.repository.SoftDeleteShipmentById(ctx, &dto.SoftDeleteShipmentByIdParams{ShipmentId: input.ShipmentId})
	if err != nil {
		return nil, s.mapShipmentError(err)
	}

	return &dto.SoftDeleteShipmentResponse{Shipment: shipment}, nil
}

func (s *service) RestoreShipment(ctx context.Context, input *dto.RestoreShipmentInput) (*dto.RestoreShipmentResponse, error) {
	if input.ShipmentId == uuid.Nil {
		return nil, s.grpc.InvalidArgument("ShipmentId không hợp lệ")
	}

	shipment, err := s.repository.RestoreShipmentById(ctx, &dto.RestoreShipmentByIdParams{ShipmentId: input.ShipmentId})
	if err != nil {
		return nil, s.mapShipmentError(err)
	}

	return &dto.RestoreShipmentResponse{Shipment: shipment}, nil
}

func (s *service) mapShipmentError(err error) error {
	if errors.Is(err, ErrShipmentNotFound) {
		return s.grpc.NotFound("Thông tin vận chuyển không tồn tại")
	}
	return s.grpc.MapDBToGRPC(err, "Lỗi xử lý vận chuyển")
}

func resolvePagination(p *grpcDto.PaginationRequest) (page int64, limit int64, offset int64, order string) {
	page = defaultPage
	limit = defaultLimit
	order = "DESC"

	if p != nil {
		if p.Page != nil && *p.Page > 0 {
			page = *p.Page
		}
		if p.Limit != nil && *p.Limit > 0 {
			limit = *p.Limit
		}
		if p.Order != nil {
			order = p.Order.String()
		}
	}

	offset = (page - 1) * limit
	return page, limit, offset, order
}

func pagination(page int64, limit int64, total int64) *grpcDto.PaginationResponse {
	totalPages := int64(0)
	if limit > 0 {
		totalPages = (total + limit - 1) / limit
	}

	return &grpcDto.PaginationResponse{
		CurrentPage: page,
		PageSize:    limit,
		TotalItems:  total,
		TotalPages:  totalPages,
	}
}

func stringValue(value *string, fallback string) string {
	if value == nil || *value == "" {
		return fallback
	}
	return *value
}

func boolValue(value *bool) bool {
	return value != nil && *value
}

func shipmentResponseFromCreateShipmentResult(result *dto.CreateShipmentResult) *dto.ShipmentResponse {
	if result == nil {
		return nil
	}
	return &dto.ShipmentResponse{
		ShipmentId:     result.ShipmentId.String(),
		OrderId:        result.OrderId.String(),
		Carrier:        result.Carrier,
		TrackingNumber: result.TrackingNumber,
		Status:         result.Status,
		ShippedAt:      result.ShippedAt,
		DeliveredAt:    result.DeliveredAt,
		CreatedAt:      &result.CreatedAt,
		UpdatedAt:      &result.UpdatedAt,
		DeletedAt:      result.DeletedAt,
	}
}

func shipmentResponseFromGetShipmentByIdResult(result *dto.GetShipmentByIdResult) *dto.ShipmentResponse {
	if result == nil {
		return nil
	}
	return &dto.ShipmentResponse{
		ShipmentId:     result.ShipmentId.String(),
		OrderId:        result.OrderId.String(),
		Carrier:        result.Carrier,
		TrackingNumber: result.TrackingNumber,
		Status:         result.Status,
		ShippedAt:      result.ShippedAt,
		DeliveredAt:    result.DeliveredAt,
		CreatedAt:      &result.CreatedAt,
		UpdatedAt:      &result.UpdatedAt,
		DeletedAt:      result.DeletedAt,
	}
}

func shipmentResponseFromGetShipmentByOrderIdResult(result *dto.GetShipmentByOrderIdResult) *dto.ShipmentResponse {
	if result == nil {
		return nil
	}
	return &dto.ShipmentResponse{
		ShipmentId:     result.ShipmentId.String(),
		OrderId:        result.OrderId.String(),
		Carrier:        result.Carrier,
		TrackingNumber: result.TrackingNumber,
		Status:         result.Status,
		ShippedAt:      result.ShippedAt,
		DeliveredAt:    result.DeliveredAt,
		CreatedAt:      &result.CreatedAt,
		UpdatedAt:      &result.UpdatedAt,
		DeletedAt:      result.DeletedAt,
	}
}

func shipmentResponseFromGetShipmentByTrackingNumberResult(result *dto.GetShipmentByTrackingNumberResult) *dto.ShipmentResponse {
	if result == nil {
		return nil
	}
	return &dto.ShipmentResponse{
		ShipmentId:     result.ShipmentId.String(),
		OrderId:        result.OrderId.String(),
		Carrier:        result.Carrier,
		TrackingNumber: result.TrackingNumber,
		Status:         result.Status,
		ShippedAt:      result.ShippedAt,
		DeliveredAt:    result.DeliveredAt,
		CreatedAt:      &result.CreatedAt,
		UpdatedAt:      &result.UpdatedAt,
		DeletedAt:      result.DeletedAt,
	}
}

func shipmentResponsesFromListShipmentsResults(results []*dto.ListShipmentsResult) []*dto.ShipmentResponse {
	shipments := make([]*dto.ShipmentResponse, 0, len(results))
	for _, result := range results {
		if result == nil {
			continue
		}
		shipments = append(shipments, &dto.ShipmentResponse{
			ShipmentId:     result.ShipmentId.String(),
			OrderId:        result.OrderId.String(),
			Carrier:        result.Carrier,
			TrackingNumber: result.TrackingNumber,
			Status:         result.Status,
			ShippedAt:      result.ShippedAt,
			DeliveredAt:    result.DeliveredAt,
			CreatedAt:      &result.CreatedAt,
			UpdatedAt:      &result.UpdatedAt,
			DeletedAt:      result.DeletedAt,
		})
	}
	return shipments
}

func shipmentResponseFromUpdateShipmentStatusByIdResult(result *dto.UpdateShipmentStatusByIdResult) *dto.ShipmentResponse {
	if result == nil {
		return nil
	}
	return &dto.ShipmentResponse{
		ShipmentId:     result.ShipmentId.String(),
		OrderId:        result.OrderId.String(),
		Carrier:        result.Carrier,
		TrackingNumber: result.TrackingNumber,
		Status:         result.Status,
		ShippedAt:      result.ShippedAt,
		DeliveredAt:    result.DeliveredAt,
		CreatedAt:      &result.CreatedAt,
		UpdatedAt:      &result.UpdatedAt,
		DeletedAt:      result.DeletedAt,
	}
}

func shipmentResponseFromUpdateTrackingInfoByIdResult(result *dto.UpdateTrackingInfoByIdResult) *dto.ShipmentResponse {
	if result == nil {
		return nil
	}
	return &dto.ShipmentResponse{
		ShipmentId:     result.ShipmentId.String(),
		OrderId:        result.OrderId.String(),
		Carrier:        result.Carrier,
		TrackingNumber: result.TrackingNumber,
		Status:         result.Status,
		ShippedAt:      result.ShippedAt,
		DeliveredAt:    result.DeliveredAt,
		CreatedAt:      &result.CreatedAt,
		UpdatedAt:      &result.UpdatedAt,
		DeletedAt:      result.DeletedAt,
	}
}

func shipmentResponseFromSoftDeleteShipmentByIdResult(result *dto.SoftDeleteShipmentByIdResult) *dto.ShipmentResponse {
	if result == nil {
		return nil
	}
	return &dto.ShipmentResponse{
		ShipmentId:     result.ShipmentId.String(),
		OrderId:        result.OrderId.String(),
		Carrier:        result.Carrier,
		TrackingNumber: result.TrackingNumber,
		Status:         result.Status,
		ShippedAt:      result.ShippedAt,
		DeliveredAt:    result.DeliveredAt,
		CreatedAt:      &result.CreatedAt,
		UpdatedAt:      &result.UpdatedAt,
		DeletedAt:      result.DeletedAt,
	}
}

func shipmentResponseFromRestoreShipmentByIdResult(result *dto.RestoreShipmentByIdResult) *dto.ShipmentResponse {
	if result == nil {
		return nil
	}
	return &dto.ShipmentResponse{
		ShipmentId:     result.ShipmentId.String(),
		OrderId:        result.OrderId.String(),
		Carrier:        result.Carrier,
		TrackingNumber: result.TrackingNumber,
		Status:         result.Status,
		ShippedAt:      result.ShippedAt,
		DeliveredAt:    result.DeliveredAt,
		CreatedAt:      &result.CreatedAt,
		UpdatedAt:      &result.UpdatedAt,
		DeletedAt:      result.DeletedAt,
	}
}
