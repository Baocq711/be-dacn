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

type repositories struct {
	OrderRepository    orderV1.Repository
	PaymentRepository  paymentV1.Repository
	ShipmentRepository shipmentV1.Repository
}

type services struct {
	OrderService    orderV1.Service
	PaymentService  paymentV1.Service
	ShipmentService shipmentV1.Service
}

func RegisterAllServices(deps RegisterAllServicesDeps) {
	querier := sqlc.New(deps.Pool)
	repositories := newRepositories(querier)
	services := newServices(deps, repositories)

	RegisterOrderService(RegisterOrderServiceDeps{
		Server:     deps.Server,
		Service:    services.OrderService,
		Validation: deps.Validation,
	})
	RegisterPaymentService(RegisterPaymentServiceDeps{
		Server:     deps.Server,
		Service:    services.PaymentService,
		Validation: deps.Validation,
	})
	RegisterShipmentService(RegisterShipmentServiceDeps{
		Server:     deps.Server,
		Service:    services.ShipmentService,
		Validation: deps.Validation,
	})
}

func newRepositories(querier sqlc.Querier) repositories {
	return repositories{
		OrderRepository:    orderV1.NewRepository(querier, &orderDtoV1.RepositoryMapperImpl{}),
		PaymentRepository:  paymentV1.NewRepository(querier, &paymentDtoV1.RepositoryMapperImpl{}),
		ShipmentRepository: shipmentV1.NewRepository(querier, &shipmentDtoV1.RepositoryMapperImpl{}),
	}
}

func newServices(deps RegisterAllServicesDeps, repositories repositories) services {
	transactionManager := db.NewRepository(db.RepositoryDeps{Pool: deps.Pool})
	grpc := grpcError.New().WithComponent("Service")
	productClient := productClientV1.NewClient(deps.ProductConn)
	vnpayClient := vnpay.New(vnpay.Config{
		TmnCode:    deps.Env.VnpayTmnCode,
		HashSecret: deps.Env.VnpayHashSecret,
		PayUrl:     deps.Env.VnpayPayUrl,
		ReturnUrl:  deps.Env.VnpayReturnUrl,
		IpnUrl:     deps.Env.VnpayIpnUrl,
		ApiUrl:     deps.Env.VnpayApiUrl,
	})

	return services{
		OrderService: orderV1.NewService(orderV1.ServiceDeps{
			OrderRepository:    repositories.OrderRepository,
			PaymentRepository:  repositories.PaymentRepository,
			ShipmentRepository: repositories.ShipmentRepository,
			ProductClient:      productClient,
			Tx:                 transactionManager,
			Grpc:               grpc,
		}),
		PaymentService: paymentV1.NewService(paymentV1.ServiceDeps{
			Repository:             repositories.PaymentRepository,
			Grpc:                   grpc,
			VnpayClient:            vnpayClient,
			VnpayFrontendReturnUrl: deps.Env.VnpayFrontendReturnUrl,
		}),
		ShipmentService: shipmentV1.NewService(shipmentV1.ServiceDeps{
			Repository: repositories.ShipmentRepository,
			Grpc:       grpc,
		}),
	}
}
