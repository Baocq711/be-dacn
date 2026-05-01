package modules

import (
	"time"

	wishlistV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/wishlist/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type WishlistModuleDeps struct {
	Address    string
	Logger     *logger.Logger
	Validation *validation.Validation
}

func InitWishlistModule(deps WishlistModuleDeps) (wishlistV1.Handler, func()) {
	grpcConn, err := createConnection(deps.Address)
	if err != nil {
		deps.Logger.Error("Lỗi tạo kết nối gRPC", logger.Attr("error", err))
	}

	closeFunc := func() {
		closeConnection(grpcConn, deps.Logger)
	}

	clientDeps := wishlistV1.ClientDeps{
		Cc:     grpcConn,
		Mapper: &wishlistV1.ClientMapperImpl{},
		Timeout: wishlistV1.ClientTimeoutConfig{
			GetWishlist:        300 * time.Second,
			AddToWishlist:      300 * time.Second,
			RemoveFromWishlist: 300 * time.Second,
		},
		TimeWait: wishlistV1.ClientTimeWaitConfig{
			GetWishlist:        200 * time.Millisecond,
			AddToWishlist:      200 * time.Millisecond,
			RemoveFromWishlist: 200 * time.Millisecond,
		},
		Logger: deps.Logger,
	}
	client := wishlistV1.NewClient(clientDeps)

	serviceDeps := wishlistV1.ServiceDeps{
		Client: client,
	}
	wishlistService := wishlistV1.NewService(serviceDeps)

	handlerDeps := wishlistV1.HandlerDeps{
		Service:    wishlistService,
		Mapper:     &wishlistV1.HandlerMapperImpl{},
		Validation: deps.Validation,
	}
	return wishlistV1.NewHandler(handlerDeps), closeFunc
}
