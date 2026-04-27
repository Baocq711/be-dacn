package modules

import (
	productV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/product/v1"
	variantV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/variant/v1"
	variantDto "github.com/Baocq711/be-dacn/product-service/internal/domains/variant/v1/dto"
	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type VariantModuleDeps struct {
	VariantRepository variantV1.Repository
	ProductRepository productV1.Repository
	Grpc              *grpc.Error
	Validation        *validation.Validation
}

type VariantModuleResult struct {
	PublicHandler     productv1.VariantServiceServer
	ManagementHandler productv1.VariantManagementServiceServer
	InternalHandler   productv1.VariantInternalServiceServer
}

func InitVariantModule(deps VariantModuleDeps) VariantModuleResult {
	service := variantV1.NewService(variantV1.ServiceDeps{
		VariantRepository: deps.VariantRepository,
		ProductRepository: deps.ProductRepository,
		Grpc:              deps.Grpc,
	})

	handlerDeps := variantV1.HandlerDeps{
		VariantService: service,
		Validation:     deps.Validation,
		Mapper:         &variantDto.HandlerMapperImpl{},
	}

	return VariantModuleResult{
		PublicHandler:     variantV1.NewHandler(handlerDeps),
		ManagementHandler: variantV1.NewManagementHandler(handlerDeps),
		InternalHandler:   variantV1.NewInternalHandler(handlerDeps),
	}
}
