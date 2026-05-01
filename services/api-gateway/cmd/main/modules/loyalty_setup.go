package modules

import (
	"time"

	loyaltyV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/loyalty/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type LoyaltyModuleDeps struct {
	Address    string
	Logger     *logger.Logger
	Validation *validation.Validation
}

type LoyaltyModule struct {
	Handler           loyaltyV1.Handler
	ManagementHandler loyaltyV1.ManagementHandler
}

func InitLoyaltyModule(deps LoyaltyModuleDeps) (LoyaltyModule, func()) {
	grpcConn, err := createConnection(deps.Address)
	if err != nil {
		deps.Logger.Error("Lỗi tạo kết nối gRPC", logger.Attr("error", err))
	}

	closeFunc := func() {
		closeConnection(grpcConn, deps.Logger)
	}

	client := loyaltyV1.NewClient(loyaltyV1.ClientDeps{
		Cc:     grpcConn,
		Mapper: &loyaltyV1.ClientMapperImpl{},
		Timeout: loyaltyV1.ClientTimeoutConfig{
			GetPointsBalance: 300 * time.Second,
			GetPointHistory:  300 * time.Second,
			EarnPoints:       300 * time.Second,
			RedeemPoints:     300 * time.Second,
			RefundPoints:     300 * time.Second,
			AdjustPoints:     300 * time.Second,
		},
		TimeWait: loyaltyV1.ClientTimeWaitConfig{
			GetPointsBalance: 200 * time.Millisecond,
			GetPointHistory:  200 * time.Millisecond,
			EarnPoints:       200 * time.Millisecond,
			RedeemPoints:     200 * time.Millisecond,
			RefundPoints:     200 * time.Millisecond,
			AdjustPoints:     200 * time.Millisecond,
		},
		Logger: deps.Logger,
	})

	service := loyaltyV1.NewService(loyaltyV1.ServiceDeps{
		Client: client,
	})

	handlerDeps := loyaltyV1.HandlerDeps{
		Service:    service,
		Mapper:     &loyaltyV1.HandlerMapperImpl{},
		Validation: deps.Validation,
	}

	return LoyaltyModule{
		Handler:           loyaltyV1.NewHandler(handlerDeps),
		ManagementHandler: loyaltyV1.NewManagementHandler(handlerDeps),
	}, closeFunc
}
