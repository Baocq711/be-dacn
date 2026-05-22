package modules

import (
	"github.com/Baocq711/be-dacn/order-service/config"
	"github.com/Baocq711/be-dacn/order-service/generated/sqlc"
	cartClientV1 "github.com/Baocq711/be-dacn/order-service/internal/clients/cart/v1"
	inventoryClientV1 "github.com/Baocq711/be-dacn/order-service/internal/clients/inventory/v1"
	loyaltyClientV1 "github.com/Baocq711/be-dacn/order-service/internal/clients/loyalty/v1"
	natsClient "github.com/Baocq711/be-dacn/order-service/internal/clients/nats"
	productClientV1 "github.com/Baocq711/be-dacn/order-service/internal/clients/product/v1"
	promotionClientV1 "github.com/Baocq711/be-dacn/order-service/internal/clients/promotion/v1"
	orderV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/order/v1"
	orderDtoV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/order/v1/dto"
	paymentV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1"
	paymentDtoV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/dto"
	returnV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/return/v1"
	returnDtoV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/return/v1/dto"
	shipmentV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1"
	shipmentDtoV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/dto"
	"github.com/Baocq711/be-dacn/order-service/internal/platform/db"
	grpcError "github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/Baocq711/be-dacn/shared/pkg/vnpay"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
)

type RegisterAllServicesDeps struct {
	Server        *grpc.Server
	Pool          *pgxpool.Pool
	ProductConn   *grpc.ClientConn
	CartConn      *grpc.ClientConn
	AuthConn      *grpc.ClientConn
	Validation    *validation.Validation
	Env           *config.Env
	NatsPublisher *natsClient.LazyPublisher
	Logger        *logger.Logger
}

type repositories struct {
	OrderRepository    orderV1.Repository
	PaymentRepository  paymentV1.Repository
	ShipmentRepository shipmentV1.Repository
	ReturnRepository   returnV1.Repository
}

type repositoryMappers struct {
	OrderRepositoryMapper    orderDtoV1.RepositoryMapper
	PaymentRepositoryMapper  paymentDtoV1.RepositoryMapper
	ShipmentRepositoryMapper shipmentDtoV1.RepositoryMapper
	ReturnRepositoryMapper   returnDtoV1.RepositoryMapper
}

type services struct {
	OrderService    orderV1.Service
	PaymentService  paymentV1.Service
	ShipmentService shipmentV1.Service
	ReturnService   returnV1.Service
}

// RegisterAllServices wires every domain service onto the gRPC server.
// It also returns the OrderService so the caller can plug it into a
// background worker (e.g., the reconciliation loop) that runs alongside
// the gRPC server.
func RegisterAllServices(deps RegisterAllServicesDeps) orderV1.Service {
	querier := sqlc.New(deps.Pool)
	mappers := newRepositoryMappers()
	repositories := newRepositories(querier, mappers)
	services := newServices(deps, repositories, mappers)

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
	RegisterReturnService(RegisterReturnServiceDeps{
		Server:     deps.Server,
		Service:    services.ReturnService,
		Validation: deps.Validation,
	})

	return services.OrderService
}

func newRepositoryMappers() repositoryMappers {
	return repositoryMappers{
		OrderRepositoryMapper:    &orderDtoV1.RepositoryMapperImpl{},
		PaymentRepositoryMapper:  &paymentDtoV1.RepositoryMapperImpl{},
		ShipmentRepositoryMapper: &shipmentDtoV1.RepositoryMapperImpl{},
		ReturnRepositoryMapper:   &returnDtoV1.RepositoryMapperImpl{},
	}
}

func newRepositories(querier sqlc.Querier, mappers repositoryMappers) repositories {
	return repositories{
		OrderRepository:    orderV1.NewRepository(querier, mappers.OrderRepositoryMapper),
		PaymentRepository:  paymentV1.NewRepository(querier, mappers.PaymentRepositoryMapper),
		ShipmentRepository: shipmentV1.NewRepository(querier, mappers.ShipmentRepositoryMapper),
		ReturnRepository:   returnV1.NewRepository(querier, mappers.ReturnRepositoryMapper),
	}
}

func newServices(deps RegisterAllServicesDeps, repositories repositories, mappers repositoryMappers) services {
	transactionManager := db.NewRepository(db.RepositoryDeps{Pool: deps.Pool})
	grpcErr := grpcError.New().WithComponent("Service")
	productClient := productClientV1.NewClient(deps.ProductConn)
	cartClient := cartClientV1.NewClient(deps.CartConn)
	inventoryClient := inventoryClientV1.NewClient(deps.ProductConn)
	promotionClient := promotionClientV1.NewClient(deps.ProductConn)
	loyaltyClient := loyaltyClientV1.NewClient(deps.AuthConn)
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
			Repository:               repositories.OrderRepository,
			PaymentRepository:        repositories.PaymentRepository,
			ShipmentRepository:       repositories.ShipmentRepository,
			RepositoryMapper:         mappers.OrderRepositoryMapper,
			PaymentRepositoryMapper:  mappers.PaymentRepositoryMapper,
			ShipmentRepositoryMapper: mappers.ShipmentRepositoryMapper,
			ProductClient:            productClient,
			CartClient:               cartClient,
			InventoryClient:          inventoryClient,
			PromotionClient:          promotionClient,
			LoyaltyClient:            loyaltyClient,
			NatsPublisher:            deps.NatsPublisher,
			Tx:                       transactionManager,
			Grpc:                     grpcErr,
			Logger:                   deps.Logger,
			LoyaltyPointsPerVnd:      deps.Env.LoyaltyPointsPerVnd,
		}),
		PaymentService: paymentV1.NewService(paymentV1.ServiceDeps{
			Repository:       repositories.PaymentRepository,
			RepositoryMapper: mappers.PaymentRepositoryMapper,
			OrderRepositoryFactory: func(querier sqlc.Querier) paymentV1.OrderRepository {
				return orderV1.NewRepository(querier, mappers.OrderRepositoryMapper)
			},
			OrderRepository:        repositories.OrderRepository,
			LoyaltyClient:          loyaltyClient,
			Tx:                     transactionManager,
			Grpc:                   grpcErr,
			VnpayClient:            vnpayClient,
			VnpayFrontendReturnUrl: deps.Env.VnpayFrontendReturnUrl,
			Logger:                 deps.Logger,
		}),
		ShipmentService: shipmentV1.NewService(shipmentV1.ServiceDeps{
			Repository: repositories.ShipmentRepository,
			Grpc:       grpcErr,
		}),
		ReturnService: returnV1.NewService(returnV1.ServiceDeps{
			Repository:       repositories.ReturnRepository,
			RepositoryMapper: mappers.ReturnRepositoryMapper,
			OrderRepository:  repositories.OrderRepository,
			OrderMapper:      mappers.OrderRepositoryMapper,
			Tx:               transactionManager,
			Grpc:             grpcErr,
		}),
	}
}
