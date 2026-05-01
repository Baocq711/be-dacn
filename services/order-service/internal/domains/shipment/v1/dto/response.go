package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type GetShipmentResponse struct {
	Shipment *ShipmentResponse
}

type GetShipmentByOrderIdResponse struct {
	Shipment *ShipmentResponse
}

type GetShipmentByTrackingNumberResponse struct {
	Shipment *ShipmentResponse
}

type UpdateShipmentStatusResponse struct {
	Shipment *ShipmentResponse
}

type UpdateTrackingInfoResponse struct {
	Shipment *ShipmentResponse
}

type ListShipmentsResponse struct {
	PaginationResponse *dto.PaginationResponse
	Shipments          []*ShipmentResponse
}

type SoftDeleteShipmentResponse struct {
	Shipment *ShipmentResponse
}

type RestoreShipmentResponse struct {
	Shipment *ShipmentResponse
}

type ShipmentResponse struct {
	ShipmentId     uuid.UUID
	OrderId        uuid.UUID
	Carrier        *string
	TrackingNumber *string
	Status         enum.ShipmentStatus
	ShippedAt      *time.Time
	DeliveredAt    *time.Time
	CreatedAt      *time.Time
	UpdatedAt      *time.Time
	DeletedAt      *time.Time
}
