package v1

import "time"

type ClientTimeoutConfig struct {
	CreateReturnRequest        time.Duration
	GetReturnRequestById       time.Duration
	ListMyReturnRequests       time.Duration
	CancelReturnRequest        time.Duration
	ListReturnRequestsForAdmin time.Duration
	ApproveReturnRequest       time.Duration
	RejectReturnRequest        time.Duration
	ConfirmReturnReceived      time.Duration
	ProcessRefund              time.Duration
}

type ClientTimeWaitConfig = ClientTimeoutConfig
