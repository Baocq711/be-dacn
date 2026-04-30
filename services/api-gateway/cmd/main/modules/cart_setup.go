package modules

import (
	cartV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/cart/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type CartModuleDeps struct {
	Address    string
	Logger     *logger.Logger
	Validation *validation.Validation
}

func cartTimeoutConfig() cartV1.ClientTimeoutConfig {
	return cartV1.ClientTimeoutConfig{
		AddToCart:      defaultClientTimeout,
		GetCart:        defaultClientTimeout,
		GetAllCarts:    defaultClientTimeout,
		UpdateCartItem: defaultClientTimeout,
		RemoveFromCart: defaultClientTimeout,
		ClearCart:      defaultClientTimeout,
	}
}

func cartTimeWaitConfig() cartV1.ClientTimeWaitConfig {
	return cartV1.ClientTimeWaitConfig{
		AddToCart:      defaultClientTimeWait,
		GetCart:        defaultClientTimeWait,
		GetAllCarts:    defaultClientTimeWait,
		UpdateCartItem: defaultClientTimeWait,
		RemoveFromCart: defaultClientTimeWait,
		ClearCart:      defaultClientTimeWait,
	}
}

func InitCartModule(deps CartModuleDeps) (cartV1.Handler, func()) {
	grpcConn, closeFunc := createProductConnection(deps.Address, deps.Logger)

	client := cartV1.NewClient(cartV1.ClientDeps{
		Cc:       grpcConn,
		Mapper:   &cartV1.ClientMapperImpl{},
		Timeout:  cartTimeoutConfig(),
		TimeWait: cartTimeWaitConfig(),
		Logger:   deps.Logger,
	})

	service := cartV1.NewService(cartV1.ServiceDeps{
		Client: client,
	})

	handler := cartV1.NewHandler(cartV1.HandlerDeps{
		Service:    service,
		Mapper:     &cartV1.HandlerMapperImpl{},
		Validation: deps.Validation,
	})

	return handler, closeFunc
}
