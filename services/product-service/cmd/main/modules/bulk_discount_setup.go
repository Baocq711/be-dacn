package modules

import (
	bulkDiscountV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/bulk_discount/v1"
	bulkDiscountDto "github.com/Baocq711/be-dacn/product-service/internal/domains/bulk_discount/v1/dto"
	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type BulkDiscountModuleDeps struct {
	BulkDiscountRepository bulkDiscountV1.Repository
	Grpc                   *grpc.Error
	Validation             *validation.Validation
}

type BulkDiscountModuleResult struct {
	PublicHandler     productv1.BulkDiscountServiceServer
	InternalHandler   productv1.BulkDiscountInternalServiceServer
	ManagementHandler productv1.BulkDiscountManagementServiceServer
}

func InitBulkDiscountModule(deps BulkDiscountModuleDeps) BulkDiscountModuleResult {
	service := bulkDiscountV1.NewService(bulkDiscountV1.ServiceDeps{
		BulkDiscountRepository: deps.BulkDiscountRepository,
		Grpc:                   deps.Grpc,
	})

	handlerDeps := bulkDiscountV1.HandlerDeps{
		BulkDiscountService: service,
		Validation:          deps.Validation,
		Mapper:              &bulkDiscountDto.HandlerMapperImpl{},
	}

	return BulkDiscountModuleResult{
		PublicHandler:     bulkDiscountV1.NewHandler(handlerDeps),
		InternalHandler:   bulkDiscountV1.NewInternalHandler(handlerDeps),
		ManagementHandler: bulkDiscountV1.NewManagementHandler(handlerDeps),
	}
}
