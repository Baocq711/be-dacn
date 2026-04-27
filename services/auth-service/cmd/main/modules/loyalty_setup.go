package modules

import (
	"github.com/Baocq711/be-dacn/auth-service/generated/sqlc"
	loyaltyV1 "github.com/Baocq711/be-dacn/auth-service/internal/domains/loyalty/v1"
	loyaltyDto "github.com/Baocq711/be-dacn/auth-service/internal/domains/loyalty/v1/dto"
	authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type LoyaltyModuleDeps struct {
	Querier    sqlc.Querier
	Grpc       *grpc.Error
	Validation *validation.Validation
}

type LoyaltyModule struct {
	Handler           authv1.LoyaltyServiceServer
	ManagementHandler authv1.LoyaltyManagementServiceServer
}

func InitLoyaltyModule(deps LoyaltyModuleDeps) LoyaltyModule {
	repo := loyaltyV1.NewRepository(deps.Querier)

	service := loyaltyV1.NewService(loyaltyV1.ServiceDeps{
		LoyaltyRepository: repo,
		Grpc:              deps.Grpc,
	})

	handlerDeps := loyaltyV1.HandlerDeps{
		LoyaltyService: service,
		Validation:     deps.Validation,
		Mapper:         &loyaltyDto.HandlerMapperImpl{},
	}

	return LoyaltyModule{
		Handler:           loyaltyV1.NewHandler(handlerDeps),
		ManagementHandler: loyaltyV1.NewManagementHandler(handlerDeps),
	}
}
