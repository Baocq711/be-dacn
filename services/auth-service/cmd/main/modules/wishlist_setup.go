package modules

import (
	"github.com/Baocq711/be-dacn/auth-service/generated/sqlc"
	wishlistV1 "github.com/Baocq711/be-dacn/auth-service/internal/domains/wishlist/v1"
	wishlistDto "github.com/Baocq711/be-dacn/auth-service/internal/domains/wishlist/v1/dto"
	authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type WishlistModuleDeps struct {
	Querier    sqlc.Querier
	Grpc       *grpc.Error
	Validation *validation.Validation
}

func InitWishlistModule(deps WishlistModuleDeps) authv1.WishlistServiceServer {
	repo := wishlistV1.NewRepository(deps.Querier)

	service := wishlistV1.NewService(wishlistV1.ServiceDeps{
		WishlistRepository: repo,
		Grpc:               deps.Grpc,
	})

	return wishlistV1.NewHandler(wishlistV1.HandlerDeps{
		WishlistService: service,
		Validation:      deps.Validation,
		Mapper:          &wishlistDto.HandlerMapperImpl{},
	})
}
