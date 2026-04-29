package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/enum"
	"github.com/google/uuid"
)

type CreateShipmentResult struct {
	ShipmentId     uuid.UUID
	OrderId        uuid.UUID
	Carrier        *string
	TrackingNumber *string
	Status         enum.ShipmentStatus
	ShippedAt      *time.Time
	DeliveredAt    *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time
}

type GetShipmentByIdResult struct {
	ShipmentId     uuid.UUID
	OrderId        uuid.UUID
	Carrier        *string
	TrackingNumber *string
	Status         enum.ShipmentStatus
	ShippedAt      *time.Time
	DeliveredAt    *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time
}

type GetShipmentByOrderIdResult struct {
	ShipmentId     uuid.UUID
	OrderId        uuid.UUID
	Carrier        *string
	TrackingNumber *string
	Status         enum.ShipmentStatus
	ShippedAt      *time.Time
	DeliveredAt    *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time
}

type GetShipmentByTrackingNumberResult struct {
	ShipmentId     uuid.UUID
	OrderId        uuid.UUID
	Carrier        *string
	TrackingNumber *string
	Status         enum.ShipmentStatus
	ShippedAt      *time.Time
	DeliveredAt    *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time
}

type ListShipmentsResult struct {
	ShipmentId     uuid.UUID
	OrderId        uuid.UUID
	Carrier        *string
	TrackingNumber *string
	Status         enum.ShipmentStatus
	ShippedAt      *time.Time
	DeliveredAt    *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time
}

type RestoreShipmentByIdResult struct {
	ShipmentId     uuid.UUID
	OrderId        uuid.UUID
	Carrier        *string
	TrackingNumber *string
	Status         enum.ShipmentStatus
	ShippedAt      *time.Time
	DeliveredAt    *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time
}

type SoftDeleteShipmentByIdResult struct {
	ShipmentId     uuid.UUID
	OrderId        uuid.UUID
	Carrier        *string
	TrackingNumber *string
	Status         enum.ShipmentStatus
	ShippedAt      *time.Time
	DeliveredAt    *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time
}

type UpdateShipmentStatusByIdResult struct {
	ShipmentId     uuid.UUID
	OrderId        uuid.UUID
	Carrier        *string
	TrackingNumber *string
	Status         enum.ShipmentStatus
	ShippedAt      *time.Time
	DeliveredAt    *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time
}

type UpdateTrackingInfoByIdResult struct {
	ShipmentId     uuid.UUID
	OrderId        uuid.UUID
	Carrier        *string
	TrackingNumber *string
	Status         enum.ShipmentStatus
	ShippedAt      *time.Time
	DeliveredAt    *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time
}
