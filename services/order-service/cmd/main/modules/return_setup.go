package modules

import (
	returnV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/return/v1"
	returnDtoV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/return/v1/dto"
	orderv1 "github.com/Baocq711/be-dacn/shared/pb/order/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"google.golang.org/grpc"
)

type RegisterReturnServiceDeps struct {
	Server     *grpc.Server
	Service    returnV1.Service
	Validation *validation.Validation
}

func RegisterReturnService(deps RegisterReturnServiceDeps) {
	handlerDeps := returnV1.HandlerDeps{
		Service:    deps.Service,
		Validation: deps.Validation,
		Mapper:     &returnDtoV1.HandlerMapperImpl{},
	}

	orderv1.RegisterReturnServiceServer(deps.Server, returnV1.NewHandler(handlerDeps))
	orderv1.RegisterReturnManagementServiceServer(deps.Server, returnV1.NewManagementHandler(handlerDeps))
}
