package enum

// allowedShipmentTransitions encodes the shipment state machine.
// PENDING → SHIPPED → IN_TRANSIT → DELIVERED is the happy path. Returns
// originate from IN_TRANSIT or DELIVERED.
var allowedShipmentTransitions = map[ShipmentStatus]map[ShipmentStatus]struct{}{
	ShipmentStatus_PENDING: {
		ShipmentStatus_SHIPPED: {},
	},
	ShipmentStatus_SHIPPED: {
		ShipmentStatus_IN_TRANSIT: {},
	},
	ShipmentStatus_IN_TRANSIT: {
		ShipmentStatus_DELIVERED: {},
		ShipmentStatus_RETURNED:  {},
	},
	ShipmentStatus_DELIVERED: {
		ShipmentStatus_RETURNED: {},
	},
}

func CanTransitionShipment(from, to ShipmentStatus) bool {
	if from == to {
		return true
	}
	_, ok := allowedShipmentTransitions[from][to]
	return ok
}
