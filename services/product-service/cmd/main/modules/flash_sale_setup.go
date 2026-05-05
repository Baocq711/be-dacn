package modules

import (
	flashSaleV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/flash_sale/v1"
	flashSaleDto "github.com/Baocq711/be-dacn/product-service/internal/domains/flash_sale/v1/dto"
	"github.com/Baocq711/be-dacn/product-service/internal/platform/db"
	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type FlashSaleModuleDeps struct {
	FlashSaleRepository flashSaleV1.Repository
	Tx                  db.TxManager
	Grpc                *grpc.Error
	Validation          *validation.Validation
}

type FlashSaleModuleResult struct {
	PublicHandler     productv1.FlashSaleServiceServer
	InternalHandler   productv1.FlashSaleInternalServiceServer
	ManagementHandler productv1.FlashSaleManagementServiceServer
}

func InitFlashSaleModule(deps FlashSaleModuleDeps) FlashSaleModuleResult {
	service := flashSaleV1.NewService(flashSaleV1.ServiceDeps{
		Repository:       deps.FlashSaleRepository,
		RepositoryMapper: &flashSaleDto.RepositoryMapperImpl{},
		Tx:               deps.Tx,
		Grpc:             deps.Grpc,
	})

	handlerDeps := flashSaleV1.HandlerDeps{
		Service:    service,
		Validation: deps.Validation,
		Mapper:     &flashSaleDto.HandlerMapperImpl{},
	}

	return FlashSaleModuleResult{
		PublicHandler:     flashSaleV1.NewHandler(handlerDeps),
		InternalHandler:   flashSaleV1.NewInternalHandler(handlerDeps),
		ManagementHandler: flashSaleV1.NewManagementHandler(handlerDeps),
	}
}
