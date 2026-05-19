package dto

import (
	"github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/enum"
	"github.com/google/uuid"
)

type CountShipmentsParams struct {
	IncludeDeleted bool
	OrderId        *uuid.UUID
	Status         *enum.ShipmentStatus
	Carrier        *string
}

type CreateShipmentParams struct {
	OrderId uuid.UUID
	Status  enum.ShipmentStatus
}

type GetShipmentByIdParams struct {
	ShipmentId     uuid.UUID
	IncludeDeleted bool
}

type GetShipmentByOrderIdParams struct {
	OrderId        uuid.UUID
	IncludeDeleted bool
}

type GetShipmentByTrackingNumberParams struct {
	TrackingNumber *string
	IncludeDeleted bool
}

type ListShipmentsParams struct {
	IncludeDeleted bool
	OrderId        *uuid.UUID
	Status         *enum.ShipmentStatus
	Carrier        *string
	OrderBy        string
	Order          string
	Offset         int64
	Limit          int64
}

type RestoreShipmentByIdParams struct {
	ShipmentId uuid.UUID
}

type SoftDeleteShipmentByIdParams struct {
	ShipmentId uuid.UUID
}

type UpdateShipmentStatusByIdParams struct {
	Status         enum.ShipmentStatus
	FromStatus     enum.ShipmentStatus
	Carrier        *string
	TrackingNumber *string
	ShipmentId     uuid.UUID
}

type UpdateTrackingInfoByIdParams struct {
	Carrier        *string
	TrackingNumber *string
	ShipmentId     uuid.UUID
}
