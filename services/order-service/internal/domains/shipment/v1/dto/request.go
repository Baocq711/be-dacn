package dto

import (
	"github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
)

type GetShipmentRequest struct {
	ShipmentId     string `field:"shipmentId" validate:"required,uuidv7" mod:"trim"`
	IncludeDeleted *bool  `field:"includeDeleted" validate:"omitempty"`
}

type GetShipmentByOrderIdRequest struct {
	OrderId        string `field:"orderId" validate:"required,uuidv7" mod:"trim"`
	IncludeDeleted *bool  `field:"includeDeleted" validate:"omitempty"`
}

type GetShipmentByTrackingNumberRequest struct {
	TrackingNumber string `field:"trackingNumber" validate:"required,min=1,max=100" mod:"trim"`
	IncludeDeleted *bool  `field:"includeDeleted" validate:"omitempty"`
}

type UpdateShipmentStatusRequest struct {
	ShipmentId     string              `field:"shipmentId" validate:"required,uuidv7" mod:"trim"`
	Status         enum.ShipmentStatus `field:"status" validate:"required,gt=0"`
	Carrier        *string             `field:"carrier" validate:"omitempty,min=1,max=100" mod:"trim"`
	TrackingNumber *string             `field:"trackingNumber" validate:"omitempty,min=1,max=100" mod:"trim"`
}

type UpdateTrackingInfoRequest struct {
	ShipmentId     string `field:"shipmentId" validate:"required,uuidv7" mod:"trim"`
	Carrier        string `field:"carrier" validate:"required,min=1,max=100" mod:"trim"`
	TrackingNumber string `field:"trackingNumber" validate:"required,min=1,max=100" mod:"trim"`
}

type ListShipmentsRequest struct {
	PaginationRequest *dto.PaginationRequest `field:"paginationRequest"`
	OrderBy           *string                `field:"orderBy" validate:"omitempty,oneof=created_at updated_at carrier tracking_number status" mod:"trim"`
	Status            *enum.ShipmentStatus   `field:"status" validate:"omitempty,gt=0"`
	OrderId           *string                `field:"orderId" validate:"omitempty,uuidv7" mod:"trim"`
	Carrier           *string                `field:"carrier" validate:"omitempty,min=1,max=100" mod:"trim"`
	IncludeDeleted    *bool                  `field:"includeDeleted" validate:"omitempty"`
}

type SoftDeleteShipmentRequest struct {
	ShipmentId string `field:"shipmentId" validate:"required,uuidv7" mod:"trim"`
}

type RestoreShipmentRequest struct {
	ShipmentId string `field:"shipmentId" validate:"required,uuidv7" mod:"trim"`
}
