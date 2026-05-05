package modules

import (
	"github.com/Baocq711/be-dacn/cart-service/generated/sqlc"
	cartv1 "github.com/Baocq711/be-dacn/shared/pb/cart/v1"
	grpcError "github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
)

type RegisterAllServicesDeps struct {
	Server     *grpc.Server
	Pool       *pgxpool.Pool
	Validation *validation.Validation
}

func RegisterAllServices(deps RegisterAllServicesDeps) {
	querier := sqlc.New(deps.Pool)
	grpcErrorHandler := grpcError.New().WithComponent("Service")

	cartModule := InitCartModule(CartModuleDeps{
		Querier:    querier,
		Grpc:       grpcErrorHandler,
		Validation: deps.Validation,
	})

	cartv1.RegisterCartServiceServer(deps.Server, cartModule.Handler)
	cartv1.RegisterCartInternalServiceServer(deps.Server, cartModule.InternalHandler)
}
