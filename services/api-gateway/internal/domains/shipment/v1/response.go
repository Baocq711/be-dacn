package v1

import (
	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
	"time"
)

type ShipmentResponse struct {
	ShipmentId     string     `json:"shipmentId"`
	OrderId        string     `json:"orderId"`
	Carrier        *string    `json:"carrier,omitempty"`
	TrackingNumber *string    `json:"trackingNumber,omitempty"`
	Status         string     `json:"status"`
	ShippedAt      *time.Time `json:"shippedAt,omitempty"`
	DeliveredAt    *time.Time `json:"deliveredAt,omitempty"`
	CreatedAt      *time.Time `json:"createdAt,omitempty"`
	UpdatedAt      *time.Time `json:"updatedAt,omitempty"`
	DeletedAt      *time.Time `json:"deletedAt,omitempty"`
}

type GetShipmentResponse struct {
	Shipment *ShipmentResponse `json:"shipment"`
}
type GetShipmentByOrderIdResponse struct {
	Shipment *ShipmentResponse `json:"shipment"`
}
type GetShipmentByTrackingNumberResponse struct {
	Shipment *ShipmentResponse `json:"shipment"`
}
type ListShipmentsResponse struct {
	PaginationResponse *dto.PaginationResponse `json:"pagination"`
	Shipments          []*ShipmentResponse     `json:"shipments"`
}
type UpdateShipmentStatusResponse struct {
	Shipment *ShipmentResponse `json:"shipment"`
}
type UpdateTrackingInfoResponse struct {
	Shipment *ShipmentResponse `json:"shipment"`
}
type SoftDeleteShipmentResponse struct {
	Shipment *ShipmentResponse `json:"shipment"`
}
type RestoreShipmentResponse struct {
	Shipment *ShipmentResponse `json:"shipment"`
}
