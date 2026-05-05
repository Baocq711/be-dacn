package modules

import (
	paymentV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1"
	paymentDtoV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/dto"
	orderv1 "github.com/Baocq711/be-dacn/shared/pb/order/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"google.golang.org/grpc"
)

type RegisterPaymentServiceDeps struct {
	Server     *grpc.Server
	Service    paymentV1.Service
	Validation *validation.Validation
}

func RegisterPaymentService(deps RegisterPaymentServiceDeps) {
	handlerDeps := paymentV1.HandlerDeps{
		Service:    deps.Service,
		Validation: deps.Validation,
		Mapper:     &paymentDtoV1.HandlerMapperImpl{},
	}

	orderv1.RegisterPaymentServiceServer(deps.Server, paymentV1.NewHandler(handlerDeps))
	orderv1.RegisterPaymentManagementServiceServer(deps.Server, paymentV1.NewManagementHandler(handlerDeps))
	orderv1.RegisterPaymentInternalServiceServer(deps.Server, paymentV1.NewInternalHandler(handlerDeps))
}
