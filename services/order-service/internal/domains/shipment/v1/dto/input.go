package dto

import (
	"github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type GetShipmentInput struct {
	ShipmentId     uuid.UUID
	IncludeDeleted *bool
}

type GetShipmentByOrderIdInput struct {
	OrderId        uuid.UUID
	IncludeDeleted *bool
}

type GetShipmentByTrackingNumberInput struct {
	TrackingNumber string
	IncludeDeleted *bool
}

type UpdateShipmentStatusInput struct {
	ShipmentId     uuid.UUID
	Status         enum.ShipmentStatus
	Carrier        *string
	TrackingNumber *string
}

type UpdateTrackingInfoInput struct {
	ShipmentId     uuid.UUID
	Carrier        string
	TrackingNumber string
}

type ListShipmentsInput struct {
	PaginationRequest *dto.PaginationRequest
	OrderBy           *string
	Status            *enum.ShipmentStatus
	OrderId           *uuid.UUID
	Carrier           *string
	IncludeDeleted    *bool
}

type SoftDeleteShipmentInput struct {
	ShipmentId uuid.UUID
}

type RestoreShipmentInput struct {
	ShipmentId uuid.UUID
}
