package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/api-gateway/internal/domains/shipment/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type GetShipmentInput struct {
	ShipmentId     string
	IncludeDeleted *bool
}

type GetShipmentByOrderIdInput struct {
	OrderId        string
	IncludeDeleted *bool
}

type GetShipmentByTrackingNumberInput struct {
	TrackingNumber string
	IncludeDeleted *bool
}

type ListShipmentsInput struct {
	*dto.PaginationRequest
	OrderBy        *string
	Status         *enum.ShipmentStatus
	OrderId        *string
	Carrier        *string
	IncludeDeleted *bool
}

type UpdateShipmentStatusInput struct {
	ShipmentId     string
	Status         enum.ShipmentStatus
	Carrier        *string
	TrackingNumber *string
}

type UpdateTrackingInfoInput struct {
	ShipmentId     string
	Carrier        string
	TrackingNumber string
}

type SoftDeleteShipmentInput struct {
	ShipmentId string
}

type RestoreShipmentInput struct {
	ShipmentId string
}

type GetShipmentResult struct {
	Shipment *ShipmentResult
}

type GetShipmentByOrderIdResult struct {
	Shipment *ShipmentResult
}

type GetShipmentByTrackingNumberResult struct {
	Shipment *ShipmentResult
}

type ListShipmentsResult struct {
	PaginationResponse *dto.PaginationResponse
	Shipments          []*ShipmentResult
}

type UpdateShipmentStatusResult struct {
	Shipment *ShipmentResult
}

type UpdateTrackingInfoResult struct {
	Shipment *ShipmentResult
}

type SoftDeleteShipmentResult struct {
	Shipment *ShipmentResult
}

type RestoreShipmentResult struct {
	Shipment *ShipmentResult
}

type ShipmentResult struct {
	ShipmentId     string
	OrderId        string
	Carrier        *string
	TrackingNumber *string
	Status         enum.ShipmentStatus
	ShippedAt      *time.Time
	DeliveredAt    *time.Time
	CreatedAt      *time.Time
	UpdatedAt      *time.Time
	DeletedAt      *time.Time
}
