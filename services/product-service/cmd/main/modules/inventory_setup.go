package modules

import (
	inventoryV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/inventory/v1"
	inventoryDto "github.com/Baocq711/be-dacn/product-service/internal/domains/inventory/v1/dto"
	"github.com/Baocq711/be-dacn/product-service/internal/platform/db"
	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type InventoryModuleDeps struct {
	InventoryRepository       inventoryV1.Repository
	InventoryRepositoryMapper inventoryDto.RepositoryMapper
	Tx                        db.TxManager
	Grpc                      *grpc.Error
	Validation                *validation.Validation
}

type InventoryModuleResult struct {
	PublicHandler     productv1.InventoryServiceServer
	InternalHandler   productv1.InventoryInternalServiceServer
	ManagementHandler productv1.InventoryManagementServiceServer
}

func InitInventoryModule(deps InventoryModuleDeps) InventoryModuleResult {
	service := inventoryV1.NewService(inventoryV1.ServiceDeps{
		Repository:       deps.InventoryRepository,
		RepositoryMapper: deps.InventoryRepositoryMapper,
		Tx:               deps.Tx,
		Grpc:             deps.Grpc,
	})

	handlerDeps := inventoryV1.HandlerDeps{
		Service:    service,
		Validation: deps.Validation,
		Mapper:     &inventoryDto.HandlerMapperImpl{},
	}

	return InventoryModuleResult{
		PublicHandler:     inventoryV1.NewHandler(handlerDeps),
		InternalHandler:   inventoryV1.NewInternalHandler(handlerDeps),
		ManagementHandler: inventoryV1.NewManagementHandler(handlerDeps),
	}
}
