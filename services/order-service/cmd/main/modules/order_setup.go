package modules

import (
	orderV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/order/v1"
	orderDtoV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/order/v1/dto"
	orderv1 "github.com/Baocq711/be-dacn/shared/pb/order/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"google.golang.org/grpc"
)

type RegisterOrderServiceDeps struct {
	Server     *grpc.Server
	Service    orderV1.Service
	Validation *validation.Validation
}

func RegisterOrderService(deps RegisterOrderServiceDeps) {
	handlerDeps := orderV1.HandlerDeps{
		Service:    deps.Service,
		Validation: deps.Validation,
		Mapper:     &orderDtoV1.HandlerMapperImpl{},
	}

	orderv1.RegisterOrderServiceServer(deps.Server, orderV1.NewHandler(handlerDeps))
	orderv1.RegisterOrderManagementServiceServer(deps.Server, orderV1.NewManagementHandler(handlerDeps))
}
