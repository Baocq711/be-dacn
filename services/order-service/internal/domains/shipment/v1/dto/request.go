package dto

import (
	"github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
)

type GetShipmentRequest struct {
	ShipmentId     string `field:"shipmentId"`
	IncludeDeleted *bool  `field:"includeDeleted"`
}

type GetShipmentByOrderIdRequest struct {
	OrderId        string `field:"orderId"`
	IncludeDeleted *bool  `field:"includeDeleted"`
}

type GetShipmentByTrackingNumberRequest struct {
	TrackingNumber string `field:"trackingNumber"`
	IncludeDeleted *bool  `field:"includeDeleted"`
}

type UpdateShipmentStatusRequest struct {
	ShipmentId     string              `field:"shipmentId"`
	Status         enum.ShipmentStatus `field:"status"`
	Carrier        *string             `field:"carrier"`
	TrackingNumber *string             `field:"trackingNumber"`
}

type UpdateTrackingInfoRequest struct {
	ShipmentId     string `field:"shipmentId"`
	Carrier        string `field:"carrier"`
	TrackingNumber string `field:"trackingNumber"`
}

type ListShipmentsRequest struct {
	PaginationRequest *dto.PaginationRequest `field:"paginationRequest"`
	OrderBy           *string                `field:"orderBy"`
	Status            *enum.ShipmentStatus   `field:"status"`
	OrderId           *string                `field:"orderId"`
	Carrier           *string                `field:"carrier"`
	IncludeDeleted    *bool                  `field:"includeDeleted"`
}

type SoftDeleteShipmentRequest struct {
	ShipmentId string `field:"shipmentId"`
}

type RestoreShipmentRequest struct {
	ShipmentId string `field:"shipmentId"`
}
