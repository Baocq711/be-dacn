package modules

import (
	"github.com/Baocq711/be-dacn/cart-service/generated/sqlc"
	cartV1 "github.com/Baocq711/be-dacn/cart-service/internal/domains/cart/v1"
	cartDtoV1 "github.com/Baocq711/be-dacn/cart-service/internal/domains/cart/v1/dto"
	"github.com/Baocq711/be-dacn/cart-service/internal/platform/db"
	cartv1 "github.com/Baocq711/be-dacn/shared/pb/cart/v1"
	grpcError "github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type CartModuleDeps struct {
	Querier    sqlc.Querier
	Tx         db.TxManager
	Grpc       *grpcError.Error
	Validation *validation.Validation
}

type CartModule struct {
	Handler         cartv1.CartServiceServer
	InternalHandler cartv1.CartInternalServiceServer
}

func InitCartModule(deps CartModuleDeps) CartModule {
	repositoryMapper := &cartDtoV1.RepositoryMapperImpl{}
	repository := cartV1.NewRepository(deps.Querier, repositoryMapper)

	service := cartV1.NewService(cartV1.ServiceDeps{
		Repository:       repository,
		RepositoryMapper: repositoryMapper,
		Tx:               deps.Tx,
		Grpc:             deps.Grpc,
	})

	handlerMapper := &cartDtoV1.HandlerMapperImpl{}
	handlerDeps := cartV1.HandlerDeps{
		Service:    service,
		Validation: deps.Validation,
		Mapper:     handlerMapper,
	}

	return CartModule{
		Handler:         cartV1.NewHandler(handlerDeps),
		InternalHandler: cartV1.NewInternalHandler(handlerDeps),
	}
}
