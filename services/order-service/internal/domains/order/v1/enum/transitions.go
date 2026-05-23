package enum

// allowedOrderTransitions encodes the order state machine.
// Keys are the current state; values are the set of states we accept
// transitioning to. States not appearing as keys (CANCELLED, REFUNDED)
// are terminal — no further transitions allowed.
var allowedOrderTransitions = map[OrderStatus]map[OrderStatus]struct{}{
	OrderStatusPENDING: {
		OrderStatusCONFIRMED: {},
		OrderStatusCANCELLED: {},
	},
	OrderStatusCONFIRMED: {
		OrderStatusPACKING:   {},
		OrderStatusCANCELLED: {},
		OrderStatusREFUNDED:  {},
	},
	OrderStatusPACKING: {
		OrderStatusDELIVERING:        {},
		OrderStatusHANDED_TO_CARRIER: {},
		OrderStatusCANCELLED:         {},
	},
	OrderStatusHANDED_TO_CARRIER: {
		OrderStatusDELIVERING: {},
	},
	OrderStatusDELIVERING: {
		OrderStatusCOMPLETED: {},
		OrderStatusRETURNED:  {},
	},
	OrderStatusCOMPLETED: {
		OrderStatusRETURNED: {},
	},
	OrderStatusRETURNED: {
		OrderStatusREFUNDED: {},
	},
}

func CanTransitionOrder(from, to OrderStatus) bool {
	if from == to {
		return true
	}
	_, ok := allowedOrderTransitions[from][to]
	return ok
}
