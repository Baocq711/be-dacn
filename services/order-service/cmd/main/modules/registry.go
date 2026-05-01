package modules

import (
	"github.com/Baocq711/be-dacn/order-service/config"
	"github.com/Baocq711/be-dacn/order-service/generated/sqlc"
	productClientV1 "github.com/Baocq711/be-dacn/order-service/internal/clients/product/v1"
	orderV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/order/v1"
	orderDtoV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/order/v1/dto"
	paymentV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1"
	paymentDtoV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/dto"
	shipmentV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1"
	shipmentDtoV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/dto"
	"github.com/Baocq711/be-dacn/order-service/internal/platform/db"
	orderv1 "github.com/Baocq711/be-dacn/shared/pb/order/v1"
	grpcError "github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/Baocq711/be-dacn/shared/pkg/vnpay"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
)

type RegisterAllServicesDeps struct {
	Server      *grpc.Server
	Pool        *pgxpool.Pool
	ProductConn *grpc.ClientConn
	Validation  *validation.Validation
	Env         *config.Env
}

func RegisterAllServices(deps RegisterAllServicesDeps) {
	querier := sqlc.New(deps.Pool)
	txManager := db.NewRepository(db.RepositoryDeps{Pool: deps.Pool})
	grpcErr := grpcError.New().WithComponent("Service")

	productClient := productClientV1.NewClient(deps.ProductConn)

	orderRepository := orderV1.NewRepository(querier, &orderDtoV1.RepositoryMapperImpl{})
	paymentRepository := paymentV1.NewRepository(querier, &paymentDtoV1.RepositoryMapperImpl{})
	shipmentRepository := shipmentV1.NewRepository(querier, &shipmentDtoV1.RepositoryMapperImpl{})

	paymentService := paymentV1.NewService(paymentV1.ServiceDeps{
		Repository: paymentRepository,
		Grpc:       grpcErr,
		VnpayClient: vnpay.New(vnpay.Config{
			TmnCode:    deps.Env.VnpayTmnCode,
			HashSecret: deps.Env.VnpayHashSecret,
			PayUrl:     deps.Env.VnpayPayUrl,
			ReturnUrl:  deps.Env.VnpayReturnUrl,
			IpnUrl:     deps.Env.VnpayIpnUrl,
			ApiUrl:     deps.Env.VnpayApiUrl,
		}),
		VnpayFrontendReturnUrl: deps.Env.VnpayFrontendReturnUrl,
	})
	shipmentService := shipmentV1.NewService(shipmentV1.ServiceDeps{
		Repository: shipmentRepository,
		Grpc:       grpcErr,
	})
	orderService := orderV1.NewService(orderV1.ServiceDeps{
		OrderRepository:    orderRepository,
		PaymentRepository:  paymentRepository,
		ShipmentRepository: shipmentRepository,
		ProductClient:      productClient,
		Tx:                 txManager,
		Grpc:               grpcErr,
	})

	orderHandlerDeps := orderV1.HandlerDeps{
		Service:    orderService,
		Validation: deps.Validation,
		Mapper:     &orderDtoV1.HandlerMapperImpl{},
	}
	paymentHandlerDeps := paymentV1.HandlerDeps{
		Service:    paymentService,
		Validation: deps.Validation,
		Mapper:     &paymentDtoV1.HandlerMapperImpl{},
	}
	shipmentHandlerDeps := shipmentV1.HandlerDeps{
		Service:    shipmentService,
		Validation: deps.Validation,
		Mapper:     &shipmentDtoV1.HandlerMapperImpl{},
	}

	orderv1.RegisterOrderServiceServer(deps.Server, orderV1.NewHandler(orderHandlerDeps))
	orderv1.RegisterOrderManagementServiceServer(deps.Server, orderV1.NewManagementHandler(orderHandlerDeps))
	orderv1.RegisterPaymentServiceServer(deps.Server, paymentV1.NewHandler(paymentHandlerDeps))
	orderv1.RegisterPaymentManagementServiceServer(deps.Server, paymentV1.NewManagementHandler(paymentHandlerDeps))
	orderv1.RegisterPaymentInternalServiceServer(deps.Server, paymentV1.NewInternalHandler(paymentHandlerDeps))
	orderv1.RegisterShipmentServiceServer(deps.Server, shipmentV1.NewHandler(shipmentHandlerDeps))
	orderv1.RegisterShipmentManagementServiceServer(deps.Server, shipmentV1.NewManagementHandler(shipmentHandlerDeps))
}
