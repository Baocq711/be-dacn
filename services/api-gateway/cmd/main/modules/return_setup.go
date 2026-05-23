package modules

import (
	"time"

	returnV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/return/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type ReturnModuleDeps struct {
	Address    string
	Logger     *logger.Logger
	Validation *validation.Validation
}

type ReturnModule struct {
	Handler           returnV1.Handler
	ManagementHandler returnV1.ManagementHandler
}

func returnTimeoutConfig() returnV1.ClientTimeoutConfig {
	return returnV1.ClientTimeoutConfig{
		CreateReturnRequest:        defaultClientTimeout,
		GetReturnRequestById:       defaultClientTimeout,
		ListMyReturnRequests:       defaultClientTimeout,
		CancelReturnRequest:        defaultClientTimeout,
		ListReturnRequestsForAdmin: defaultClientTimeout,
		ApproveReturnRequest:       defaultClientTimeout,
		RejectReturnRequest:        defaultClientTimeout,
		ConfirmReturnReceived:      defaultClientTimeout,
		ProcessRefund:              defaultClientTimeout,
	}
}

func returnTimeWaitConfig() returnV1.ClientTimeWaitConfig {
	w := defaultClientTimeWait
	if w == 0 {
		w = 200 * time.Second
	}
	return returnV1.ClientTimeWaitConfig{
		CreateReturnRequest:        w,
		GetReturnRequestById:       w,
		ListMyReturnRequests:       w,
		CancelReturnRequest:        w,
		ListReturnRequestsForAdmin: w,
		ApproveReturnRequest:       w,
		RejectReturnRequest:        w,
		ConfirmReturnReceived:      w,
		ProcessRefund:              w,
	}
}

func InitReturnModule(deps ReturnModuleDeps) (ReturnModule, func()) {
	grpcConn, closeFunc := createProductConnection(deps.Address, deps.Logger)

	client := returnV1.NewClient(returnV1.ClientDeps{
		Cc:       grpcConn,
		Mapper:   &returnV1.ClientMapperImpl{},
		Timeout:  returnTimeoutConfig(),
		TimeWait: returnTimeWaitConfig(),
		Logger:   deps.Logger,
	})

	service := returnV1.NewService(returnV1.ServiceDeps{Client: client})

	handlerDeps := returnV1.HandlerDeps{
		Service:    service,
		Mapper:     &returnV1.HandlerMapperImpl{},
		Validation: deps.Validation,
	}

	return ReturnModule{
		Handler:           returnV1.NewHandler(handlerDeps),
		ManagementHandler: returnV1.NewManagementHandler(handlerDeps),
	}, closeFunc
}
