package v1

import "time"

type ClientTimeoutConfig struct {
	GetShipment                 time.Duration
	GetShipmentByOrderId        time.Duration
	GetShipmentByTrackingNumber time.Duration
	ListShipments               time.Duration
	UpdateShipmentStatus        time.Duration
	UpdateTrackingInfo          time.Duration
	SoftDeleteShipment          time.Duration
	RestoreShipment             time.Duration
}

type ClientTimeWaitConfig struct {
	GetShipment                 time.Duration
	GetShipmentByOrderId        time.Duration
	GetShipmentByTrackingNumber time.Duration
	ListShipments               time.Duration
	UpdateShipmentStatus        time.Duration
	UpdateTrackingInfo          time.Duration
	SoftDeleteShipment          time.Duration
	RestoreShipment             time.Duration
}
