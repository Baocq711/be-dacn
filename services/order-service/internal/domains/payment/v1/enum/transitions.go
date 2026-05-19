package enum

// allowedPaymentTransitions encodes the payment state machine.
// PENDING can resolve to PAID or FAILED. PAID can be REFUNDED later.
// FAILED and REFUNDED are terminal.
var allowedPaymentTransitions = map[PaymentStatus]map[PaymentStatus]struct{}{
	PaymentStatusPENDING: {
		PaymentStatusPAID:   {},
		PaymentStatusFAILED: {},
	},
	PaymentStatusPAID: {
		PaymentStatusREFUNDED: {},
	},
	// FAILED can revert to PENDING when the user explicitly retries the
	// payment (see RetryPayment in service.go). Otherwise FAILED is terminal.
	PaymentStatusFAILED: {
		PaymentStatusPENDING: {},
	},
}

func CanTransitionPayment(from, to PaymentStatus) bool {
	if from == to {
		return true
	}
	_, ok := allowedPaymentTransitions[from][to]
	return ok
}
