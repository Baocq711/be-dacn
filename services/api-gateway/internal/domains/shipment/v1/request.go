package v1

import "github.com/Baocq711/be-dacn/shared/pkg/http/dto"

type ShipmentIdUri struct {
	ShipmentId string `uri:"shipmentId" validate:"required,uuidv7" mod:"trim"`
}
type OrderIdUri struct {
	OrderId string `uri:"orderId" validate:"required,uuidv7" mod:"trim"`
}
type TrackingNumberUri struct {
	TrackingNumber string `uri:"trackingNumber" validate:"required,min=1,max=100" mod:"trim"`
}
type IncludeDeletedQuery struct {
	IncludeDeleted *bool `form:"includeDeleted" validate:"omitempty"`
}

type GetShipmentRequest struct {
	Uri   ShipmentIdUri
	Query IncludeDeletedQuery
}
type GetShipmentByOrderIdRequest struct {
	Uri   OrderIdUri
	Query IncludeDeletedQuery
}
type GetShipmentByTrackingNumberRequest struct {
	Uri   TrackingNumberUri
	Query IncludeDeletedQuery
}

type ListShipmentsQuery struct {
	*dto.PaginationRequest
	OrderBy        *string `form:"orderBy" validate:"omitempty,oneof=created_at updated_at status" mod:"trim"`
	Status         *string `form:"status" validate:"omitempty,oneof=pending shipped in_transit delivered returned" mod:"trim,lower"`
	OrderId        *string `form:"orderId" validate:"omitempty,uuidv7" mod:"trim"`
	Carrier        *string `form:"carrier" validate:"omitempty,max=100" mod:"trim"`
	IncludeDeleted *bool   `form:"includeDeleted" validate:"omitempty"`
}

type ListShipmentsRequest struct{ Query ListShipmentsQuery }

type UpdateShipmentStatusBody struct {
	Status         string  `json:"status" validate:"required,oneof=pending shipped in_transit delivered returned" mod:"trim,lower"`
	Carrier        *string `json:"carrier,omitempty" validate:"omitempty,max=100" mod:"trim"`
	TrackingNumber *string `json:"trackingNumber,omitempty" validate:"omitempty,max=100" mod:"trim"`
}

type UpdateShipmentStatusRequest struct {
	Uri  ShipmentIdUri
	Body UpdateShipmentStatusBody
}

type UpdateTrackingInfoBody struct {
	Carrier        string `json:"carrier" validate:"required,max=100" mod:"trim"`
	TrackingNumber string `json:"trackingNumber" validate:"required,max=100" mod:"trim"`
}

type UpdateTrackingInfoRequest struct {
	Uri  ShipmentIdUri
	Body UpdateTrackingInfoBody
}

type SoftDeleteShipmentRequest struct{ Uri ShipmentIdUri }
type RestoreShipmentRequest struct{ Uri ShipmentIdUri }
