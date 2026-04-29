package dto

import (
	"github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
)

type GetShipmentRequest struct {
	ShipmentId     string
	IncludeDeleted *bool
}

type GetShipmentByOrderIdRequest struct {
	OrderId        string
	IncludeDeleted *bool
}

type GetShipmentByTrackingNumberRequest struct {
	TrackingNumber string
	IncludeDeleted *bool
}

type UpdateShipmentStatusRequest struct {
	ShipmentId     string
	Status         enum.ShipmentStatus
	Carrier        *string
	TrackingNumber *string
}

type UpdateTrackingInfoRequest struct {
	ShipmentId     string
	Carrier        string
	TrackingNumber string
}

type ListShipmentsRequest struct {
	PaginationRequest *dto.PaginationRequest
	OrderBy           *string
	Status            *enum.ShipmentStatus
	OrderId           *string
	Carrier           *string
	IncludeDeleted    *bool
}

type SoftDeleteShipmentRequest struct {
	ShipmentId string
}

type RestoreShipmentRequest struct {
	ShipmentId string
}
