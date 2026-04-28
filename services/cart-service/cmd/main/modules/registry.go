package modules

import (
	"github.com/Baocq711/be-dacn/cart-service/generated/sqlc"
	cartV1 "github.com/Baocq711/be-dacn/cart-service/internal/domains/cart/v1"
	cartDtoV1 "github.com/Baocq711/be-dacn/cart-service/internal/domains/cart/v1/dto"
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
	grpc := grpcError.New().WithComponent("Service")

	repo := cartV1.NewRepository(querier, &cartDtoV1.RepositoryMapperImpl{})
	service := cartV1.NewService(cartV1.ServiceDeps{
		CartRepository: repo,
		Grpc:           grpc,
	})

	handlerDeps := cartV1.HandlerDeps{
		CartService: service,
		Validation:  deps.Validation,
		Mapper:      &cartDtoV1.HandlerMapperImpl{},
	}

	handler := cartV1.NewHandler(handlerDeps)
	internalHandler := cartV1.NewInternalHandler(handlerDeps)

	cartv1.RegisterCartServiceServer(deps.Server, handler)
	cartv1.RegisterCartInternalServiceServer(deps.Server, internalHandler)
}
