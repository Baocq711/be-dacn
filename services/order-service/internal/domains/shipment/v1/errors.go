package v1

import "errors"

var (
	ErrShipmentNotFound        = errors.New("shipment not found")
	ErrInvalidStatusTransition = errors.New("invalid shipment status transition")
)
