package modules

import (
	promotionV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/promotion/v1"
	promotionDtoV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/promotion/v1/dto"
	"github.com/Baocq711/be-dacn/product-service/internal/platform/db"
	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type PromotionModuleDeps struct {
	PromotionRepository promotionV1.Repository
	Tx                  db.TxManager
	Grpc                *grpc.Error
	Validation          *validation.Validation
}

type PromotionModuleResult struct {
	PublicHandler     productv1.PromotionServiceServer
	ManagementHandler productv1.PromotionManagementServiceServer
	InternalHandler   productv1.PromotionInternalServiceServer
}

func InitPromotionModule(deps PromotionModuleDeps) PromotionModuleResult {
	service := promotionV1.NewService(promotionV1.ServiceDeps{
		Repository:       deps.PromotionRepository,
		RepositoryMapper: &promotionDtoV1.RepositoryMapperImpl{},
		Tx:               deps.Tx,
		Grpc:             deps.Grpc,
	})

	handlerDeps := promotionV1.HandlerDeps{
		Service:    service,
		Validation: deps.Validation,
		Mapper:     &promotionDtoV1.HandlerMapperImpl{},
	}

	return PromotionModuleResult{
		PublicHandler:     promotionV1.NewHandler(handlerDeps),
		ManagementHandler: promotionV1.NewManagementHandler(handlerDeps),
		InternalHandler:   promotionV1.NewInternalHandler(handlerDeps),
	}
}
