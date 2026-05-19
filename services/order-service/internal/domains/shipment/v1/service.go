package v1

import (
	"context"
	"errors"
	"fmt"

	"github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/dto"
	shipmentEnum "github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
)

type ServiceDeps struct {
	Repository Repository
	Grpc       *grpc.Error
}

type Service interface {
	GetShipment(context.Context, *dto.GetShipmentInput, metadata.RequestMetadata) (*dto.GetShipmentResponse, error)
	GetShipmentByOrderId(context.Context, *dto.GetShipmentByOrderIdInput, metadata.RequestMetadata) (*dto.GetShipmentByOrderIdResponse, error)
	GetShipmentByTrackingNumber(context.Context, *dto.GetShipmentByTrackingNumberInput, metadata.RequestMetadata) (*dto.GetShipmentByTrackingNumberResponse, error)
	ListShipments(context.Context, *dto.ListShipmentsInput, metadata.RequestMetadata) (*dto.ListShipmentsResponse, error)
	UpdateShipmentStatus(context.Context, *dto.UpdateShipmentStatusInput, metadata.RequestMetadata) (*dto.UpdateShipmentStatusResponse, error)
	UpdateTrackingInfo(context.Context, *dto.UpdateTrackingInfoInput, metadata.RequestMetadata) (*dto.UpdateTrackingInfoResponse, error)
	SoftDeleteShipment(context.Context, *dto.SoftDeleteShipmentInput, metadata.RequestMetadata) (*dto.SoftDeleteShipmentResponse, error)
	RestoreShipment(context.Context, *dto.RestoreShipmentInput, metadata.RequestMetadata) (*dto.RestoreShipmentResponse, error)
}

type service struct {
	repository Repository
	grpc       *grpc.Error
}

func NewService(deps ServiceDeps) Service {
	return &service{repository: deps.Repository, grpc: deps.Grpc}
}

func (s *service) GetShipment(ctx context.Context, input *dto.GetShipmentInput, md metadata.RequestMetadata) (*dto.GetShipmentResponse, error) {
	shipment, err := s.repository.GetShipmentById(ctx, &dto.GetShipmentByIdParams{
		ShipmentId:     input.ShipmentId,
		IncludeDeleted: input.IncludeDeleted != nil && *input.IncludeDeleted,
	})
	if err != nil {
		if errors.Is(err, ErrShipmentNotFound) {
			return nil, s.grpc.NotFound("Vận chuyển không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý vận chuyển")
	}

	return &dto.GetShipmentResponse{
		Shipment: &dto.ShipmentResponse{
			ShipmentId:     shipment.ShipmentId,
			OrderId:        shipment.OrderId,
			Status:         shipment.Status,
			Carrier:        shipment.Carrier,
			TrackingNumber: shipment.TrackingNumber,
			ShippedAt:      shipment.ShippedAt,
			DeliveredAt:    shipment.DeliveredAt,
			CreatedAt:      &shipment.CreatedAt,
			UpdatedAt:      &shipment.UpdatedAt,
			DeletedAt:      shipment.DeletedAt,
		},
	}, nil
}

func (s *service) GetShipmentByOrderId(ctx context.Context, input *dto.GetShipmentByOrderIdInput, md metadata.RequestMetadata) (*dto.GetShipmentByOrderIdResponse, error) {
	shipment, err := s.repository.GetShipmentByOrderId(ctx, &dto.GetShipmentByOrderIdParams{
		OrderId:        input.OrderId,
		IncludeDeleted: input.IncludeDeleted != nil && *input.IncludeDeleted,
	})
	if err != nil {
		if errors.Is(err, ErrShipmentNotFound) {
			return nil, s.grpc.NotFound("Vận chuyển không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý vận chuyển")
	}

	return &dto.GetShipmentByOrderIdResponse{
		Shipment: &dto.ShipmentResponse{
			ShipmentId:     shipment.ShipmentId,
			OrderId:        shipment.OrderId,
			Status:         shipment.Status,
			Carrier:        shipment.Carrier,
			TrackingNumber: shipment.TrackingNumber,
			ShippedAt:      shipment.ShippedAt,
			DeliveredAt:    shipment.DeliveredAt,
			CreatedAt:      &shipment.CreatedAt,
			UpdatedAt:      &shipment.UpdatedAt,
			DeletedAt:      shipment.DeletedAt,
		},
	}, nil
}

func (s *service) GetShipmentByTrackingNumber(ctx context.Context, input *dto.GetShipmentByTrackingNumberInput, md metadata.RequestMetadata) (*dto.GetShipmentByTrackingNumberResponse, error) {
	shipment, err := s.repository.GetShipmentByTrackingNumber(ctx, &dto.GetShipmentByTrackingNumberParams{
		TrackingNumber: &input.TrackingNumber,
		IncludeDeleted: input.IncludeDeleted != nil && *input.IncludeDeleted,
	})
	if err != nil {
		if errors.Is(err, ErrShipmentNotFound) {
			return nil, s.grpc.NotFound("Vận chuyển không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý vận chuyển")
	}

	return &dto.GetShipmentByTrackingNumberResponse{
		Shipment: &dto.ShipmentResponse{
			ShipmentId:     shipment.ShipmentId,
			OrderId:        shipment.OrderId,
			Status:         shipment.Status,
			Carrier:        shipment.Carrier,
			TrackingNumber: shipment.TrackingNumber,
			ShippedAt:      shipment.ShippedAt,
			DeliveredAt:    shipment.DeliveredAt,
			CreatedAt:      &shipment.CreatedAt,
			UpdatedAt:      &shipment.UpdatedAt,
			DeletedAt:      shipment.DeletedAt,
		},
	}, nil
}

func (s *service) ListShipments(ctx context.Context, input *dto.ListShipmentsInput, md metadata.RequestMetadata) (*dto.ListShipmentsResponse, error) {
	var page, limit int64 = 1, 10
	order := "DESC"
	if p := input.PaginationRequest; p != nil {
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
	offset := (page - 1) * limit
	orderBy := "created_at"
	if input.OrderBy != nil && *input.OrderBy != "" {
		orderBy = *input.OrderBy
	}
	includeDeleted := input.IncludeDeleted != nil && *input.IncludeDeleted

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

	var totalPages int64
	if limit > 0 {
		totalPages = (total + limit - 1) / limit
	}

	var shipmentsResponse []*dto.ShipmentResponse
	for _, shipment := range shipments {
		shipmentsResponse = append(shipmentsResponse, &dto.ShipmentResponse{
			ShipmentId:     shipment.ShipmentId,
			OrderId:        shipment.OrderId,
			Status:         shipment.Status,
			Carrier:        shipment.Carrier,
			TrackingNumber: shipment.TrackingNumber,
			ShippedAt:      shipment.ShippedAt,
			DeliveredAt:    shipment.DeliveredAt,
			CreatedAt:      &shipment.CreatedAt,
			UpdatedAt:      &shipment.UpdatedAt,
			DeletedAt:      shipment.DeletedAt,
		})
	}

	return &dto.ListShipmentsResponse{
		Shipments: shipmentsResponse,
		PaginationResponse: &grpcDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  total,
			TotalPages:  totalPages,
		},
	}, nil
}

func (s *service) UpdateShipmentStatus(ctx context.Context, input *dto.UpdateShipmentStatusInput, md metadata.RequestMetadata) (*dto.UpdateShipmentStatusResponse, error) {
	existing, err := s.repository.GetShipmentById(ctx, &dto.GetShipmentByIdParams{ShipmentId: input.ShipmentId})
	if err != nil {
		if errors.Is(err, ErrShipmentNotFound) {
			return nil, s.grpc.NotFound("Vận chuyển không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý vận chuyển")
	}
	if !shipmentEnum.CanTransitionShipment(existing.Status, input.Status) {
		return nil, s.grpc.FailedPrecondition(fmt.Sprintf("Không thể chuyển trạng thái vận chuyển %s → %s", existing.Status, input.Status))
	}

	shipment, err := s.repository.UpdateShipmentStatusById(ctx, &dto.UpdateShipmentStatusByIdParams{
		ShipmentId:     input.ShipmentId,
		Status:         input.Status,
		FromStatus:     existing.Status,
		Carrier:        input.Carrier,
		TrackingNumber: input.TrackingNumber,
	})
	if err != nil {
		if errors.Is(err, ErrShipmentNotFound) {
			return nil, s.grpc.NotFound("Vận chuyển không tồn tại")
		}
		if errors.Is(err, ErrInvalidStatusTransition) {
			return nil, s.grpc.FailedPrecondition("Vận chuyển đã được cập nhật trạng thái bởi tiến trình khác")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý vận chuyển")
	}

	return &dto.UpdateShipmentStatusResponse{
		Shipment: &dto.ShipmentResponse{
			ShipmentId:     shipment.ShipmentId,
			OrderId:        shipment.OrderId,
			Status:         shipment.Status,
			Carrier:        shipment.Carrier,
			TrackingNumber: shipment.TrackingNumber,
			ShippedAt:      shipment.ShippedAt,
			DeliveredAt:    shipment.DeliveredAt,
			CreatedAt:      &shipment.CreatedAt,
			UpdatedAt:      &shipment.UpdatedAt,
			DeletedAt:      shipment.DeletedAt,
		},
	}, nil
}

func (s *service) UpdateTrackingInfo(ctx context.Context, input *dto.UpdateTrackingInfoInput, md metadata.RequestMetadata) (*dto.UpdateTrackingInfoResponse, error) {
	shipment, err := s.repository.UpdateTrackingInfoById(ctx, &dto.UpdateTrackingInfoByIdParams{
		ShipmentId:     input.ShipmentId,
		Carrier:        &input.Carrier,
		TrackingNumber: &input.TrackingNumber,
	})
	if err != nil {
		if errors.Is(err, ErrShipmentNotFound) {
			return nil, s.grpc.NotFound("Vận chuyển không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý vận chuyển")
	}

	return &dto.UpdateTrackingInfoResponse{
		Shipment: &dto.ShipmentResponse{
			ShipmentId:     shipment.ShipmentId,
			OrderId:        shipment.OrderId,
			Status:         shipment.Status,
			Carrier:        shipment.Carrier,
			TrackingNumber: shipment.TrackingNumber,
			ShippedAt:      shipment.ShippedAt,
			DeliveredAt:    shipment.DeliveredAt,
			CreatedAt:      &shipment.CreatedAt,
			UpdatedAt:      &shipment.UpdatedAt,
			DeletedAt:      shipment.DeletedAt,
		},
	}, nil
}

func (s *service) SoftDeleteShipment(ctx context.Context, input *dto.SoftDeleteShipmentInput, md metadata.RequestMetadata) (*dto.SoftDeleteShipmentResponse, error) {
	shipment, err := s.repository.SoftDeleteShipmentById(ctx, &dto.SoftDeleteShipmentByIdParams{ShipmentId: input.ShipmentId})
	if err != nil {
		if errors.Is(err, ErrShipmentNotFound) {
			return nil, s.grpc.NotFound("Vận chuyển không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý vận chuyển")
	}

	return &dto.SoftDeleteShipmentResponse{
		Shipment: &dto.ShipmentResponse{
			ShipmentId:     shipment.ShipmentId,
			OrderId:        shipment.OrderId,
			Status:         shipment.Status,
			Carrier:        shipment.Carrier,
			TrackingNumber: shipment.TrackingNumber,
			ShippedAt:      shipment.ShippedAt,
			DeliveredAt:    shipment.DeliveredAt,
			CreatedAt:      &shipment.CreatedAt,
			UpdatedAt:      &shipment.UpdatedAt,
			DeletedAt:      shipment.DeletedAt,
		},
	}, nil
}

func (s *service) RestoreShipment(ctx context.Context, input *dto.RestoreShipmentInput, md metadata.RequestMetadata) (*dto.RestoreShipmentResponse, error) {
	shipment, err := s.repository.RestoreShipmentById(ctx, &dto.RestoreShipmentByIdParams{ShipmentId: input.ShipmentId})
	if err != nil {
		if errors.Is(err, ErrShipmentNotFound) {
			return nil, s.grpc.NotFound("Vận chuyển không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý vận chuyển")
	}

	return &dto.RestoreShipmentResponse{
		Shipment: &dto.ShipmentResponse{
			ShipmentId:     shipment.ShipmentId,
			OrderId:        shipment.OrderId,
			Status:         shipment.Status,
			Carrier:        shipment.Carrier,
			TrackingNumber: shipment.TrackingNumber,
			ShippedAt:      shipment.ShippedAt,
			DeliveredAt:    shipment.DeliveredAt,
			CreatedAt:      &shipment.CreatedAt,
			UpdatedAt:      &shipment.UpdatedAt,
			DeletedAt:      shipment.DeletedAt,
		},
	}, nil
}
