package modules

import (
	shipmentV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1"
	shipmentDtoV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/dto"
	orderv1 "github.com/Baocq711/be-dacn/shared/pb/order/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"google.golang.org/grpc"
)

type RegisterShipmentServiceDeps struct {
	Server     *grpc.Server
	Service    shipmentV1.Service
	Validation *validation.Validation
}

func RegisterShipmentService(deps RegisterShipmentServiceDeps) {
	handlerDeps := shipmentV1.HandlerDeps{
		Service:    deps.Service,
		Validation: deps.Validation,
		Mapper:     &shipmentDtoV1.HandlerMapperImpl{},
	}

	orderv1.RegisterShipmentServiceServer(deps.Server, shipmentV1.NewHandler(handlerDeps))
	orderv1.RegisterShipmentManagementServiceServer(deps.Server, shipmentV1.NewManagementHandler(handlerDeps))
}
