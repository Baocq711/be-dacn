package modules

import (
	orderV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/order/v1"
	paymentV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/payment/v1"
	shipmentV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/shipment/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type OrderModuleDeps struct {
	Address    string
	Logger     *logger.Logger
	Validation *validation.Validation
}

type PaymentModuleDeps struct {
	Address           string
	Logger            *logger.Logger
	Validation        *validation.Validation
	FrontendReturnURL string
}

type ShipmentModuleDeps struct {
	Address    string
	Logger     *logger.Logger
	Validation *validation.Validation
}

type OrderModule struct {
	Handler           orderV1.Handler
	ManagementHandler orderV1.ManagementHandler
}

type PaymentModule struct {
	Handler           paymentV1.Handler
	ManagementHandler paymentV1.ManagementHandler
}

type ShipmentModule struct {
	Handler           shipmentV1.Handler
	ManagementHandler shipmentV1.ManagementHandler
}

func orderTimeoutConfig() orderV1.ClientTimeoutConfig {
	return orderV1.ClientTimeoutConfig{
		CreateOrder:                defaultClientTimeout,
		CreateExchangeOrder:        defaultClientTimeout,
		CreateReturnOrder:          defaultClientTimeout,
		GetOrder:                   defaultClientTimeout,
		GetOrderRelationsByOrderId: defaultClientTimeout,
		ListMyOrders:               defaultClientTimeout,
		CancelOrder:                defaultClientTimeout,
		ListOrders:                 defaultClientTimeout,
		UpdateOrderStatus:          defaultClientTimeout,
		SoftDeleteOrder:            defaultClientTimeout,
		RestoreOrder:               defaultClientTimeout,
	}
}

func orderTimeWaitConfig() orderV1.ClientTimeWaitConfig {
	return orderV1.ClientTimeWaitConfig{
		CreateOrder:                defaultClientTimeWait,
		CreateExchangeOrder:        defaultClientTimeWait,
		CreateReturnOrder:          defaultClientTimeWait,
		GetOrder:                   defaultClientTimeWait,
		GetOrderRelationsByOrderId: defaultClientTimeWait,
		ListMyOrders:               defaultClientTimeWait,
		CancelOrder:                defaultClientTimeWait,
		ListOrders:                 defaultClientTimeWait,
		UpdateOrderStatus:          defaultClientTimeWait,
		SoftDeleteOrder:            defaultClientTimeWait,
		RestoreOrder:               defaultClientTimeWait,
	}
}

func paymentTimeoutConfig() paymentV1.ClientTimeoutConfig {
	return paymentV1.ClientTimeoutConfig{
		GetPayment:          defaultClientTimeout,
		GetPaymentByOrderId: defaultClientTimeout,
		ListPayments:        defaultClientTimeout,
		UpdatePaymentMethod: defaultClientTimeout,
		UpdatePaymentStatus: defaultClientTimeout,
		RetryPayment:        defaultClientTimeout,
		CreatePaymentURL:    defaultClientTimeout,
		SoftDeletePayment:   defaultClientTimeout,
		RestorePayment:      defaultClientTimeout,
		RefundPayment:       defaultClientTimeout,
	}
}

func paymentTimeWaitConfig() paymentV1.ClientTimeWaitConfig {
	return paymentV1.ClientTimeWaitConfig{
		GetPayment:          defaultClientTimeWait,
		GetPaymentByOrderId: defaultClientTimeWait,
		ListPayments:        defaultClientTimeWait,
		UpdatePaymentMethod: defaultClientTimeWait,
		UpdatePaymentStatus: defaultClientTimeWait,
		RetryPayment:        defaultClientTimeWait,
		CreatePaymentURL:    defaultClientTimeWait,
		SoftDeletePayment:   defaultClientTimeWait,
		RestorePayment:      defaultClientTimeWait,
		RefundPayment:       defaultClientTimeWait,
	}
}

func shipmentTimeoutConfig() shipmentV1.ClientTimeoutConfig {
	return shipmentV1.ClientTimeoutConfig{
		GetShipment:                 defaultClientTimeout,
		GetShipmentByOrderId:        defaultClientTimeout,
		GetShipmentByTrackingNumber: defaultClientTimeout,
		ListShipments:               defaultClientTimeout,
		UpdateShipmentStatus:        defaultClientTimeout,
		UpdateTrackingInfo:          defaultClientTimeout,
		SoftDeleteShipment:          defaultClientTimeout,
		RestoreShipment:             defaultClientTimeout,
	}
}

func shipmentTimeWaitConfig() shipmentV1.ClientTimeWaitConfig {
	return shipmentV1.ClientTimeWaitConfig{
		GetShipment:                 defaultClientTimeWait,
		GetShipmentByOrderId:        defaultClientTimeWait,
		GetShipmentByTrackingNumber: defaultClientTimeWait,
		ListShipments:               defaultClientTimeWait,
		UpdateShipmentStatus:        defaultClientTimeWait,
		UpdateTrackingInfo:          defaultClientTimeWait,
		SoftDeleteShipment:          defaultClientTimeWait,
		RestoreShipment:             defaultClientTimeWait,
	}
}

func InitOrderModule(deps OrderModuleDeps) (OrderModule, func()) {
	grpcConn, closeFunc := createProductConnection(deps.Address, deps.Logger)

	client := orderV1.NewClient(orderV1.ClientDeps{
		Cc:       grpcConn,
		Mapper:   &orderV1.ClientMapperImpl{},
		Timeout:  orderTimeoutConfig(),
		TimeWait: orderTimeWaitConfig(),
		Logger:   deps.Logger,
	})

	service := orderV1.NewService(orderV1.ServiceDeps{
		Client: client,
	})

	handlerDeps := orderV1.HandlerDeps{
		Service:    service,
		Mapper:     &orderV1.HandlerMapperImpl{},
		Validation: deps.Validation,
	}

	return OrderModule{
		Handler:           orderV1.NewHandler(handlerDeps),
		ManagementHandler: orderV1.NewManagementHandler(handlerDeps),
	}, closeFunc
}

func InitPaymentModule(deps PaymentModuleDeps) (PaymentModule, func()) {
	grpcConn, closeFunc := createProductConnection(deps.Address, deps.Logger)

	client := paymentV1.NewClient(paymentV1.ClientDeps{
		Cc:       grpcConn,
		Mapper:   &paymentV1.ClientMapperImpl{},
		Timeout:  paymentTimeoutConfig(),
		TimeWait: paymentTimeWaitConfig(),
		Logger:   deps.Logger,
	})

	service := paymentV1.NewService(paymentV1.ServiceDeps{
		Client: client,
	})

	handlerDeps := paymentV1.HandlerDeps{
		Service:           service,
		Mapper:            &paymentV1.HandlerMapperImpl{},
		Validation:        deps.Validation,
		FrontendReturnURL: deps.FrontendReturnURL,
	}

	return PaymentModule{
		Handler:           paymentV1.NewHandler(handlerDeps),
		ManagementHandler: paymentV1.NewManagementHandler(handlerDeps),
	}, closeFunc
}

func InitShipmentModule(deps ShipmentModuleDeps) (ShipmentModule, func()) {
	grpcConn, closeFunc := createProductConnection(deps.Address, deps.Logger)

	client := shipmentV1.NewClient(shipmentV1.ClientDeps{
		Cc:       grpcConn,
		Mapper:   &shipmentV1.ClientMapperImpl{},
		Timeout:  shipmentTimeoutConfig(),
		TimeWait: shipmentTimeWaitConfig(),
		Logger:   deps.Logger,
	})

	service := shipmentV1.NewService(shipmentV1.ServiceDeps{
		Client: client,
	})

	handlerDeps := shipmentV1.HandlerDeps{
		Service:    service,
		Mapper:     &shipmentV1.HandlerMapperImpl{},
		Validation: deps.Validation,
	}

	return ShipmentModule{
		Handler:           shipmentV1.NewHandler(handlerDeps),
		ManagementHandler: shipmentV1.NewManagementHandler(handlerDeps),
	}, closeFunc
}
