package modules

import (
	categoryV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/category/v1"
	productV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/product/v1"
	productDto "github.com/Baocq711/be-dacn/product-service/internal/domains/product/v1/dto"
	tagV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/tag/v1"
	variantV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/variant/v1"
	variantDto "github.com/Baocq711/be-dacn/product-service/internal/domains/variant/v1/dto"
	"github.com/Baocq711/be-dacn/product-service/internal/platform/cache"
	"github.com/Baocq711/be-dacn/product-service/internal/platform/db"
	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type ProductModuleDeps struct {
	ProductRepository  productV1.Repository
	CategoryRepository categoryV1.Repository
	VariantRepository  variantV1.Repository
	TagRepository      tagV1.Repository
	Cache              *cache.ProductCache
	TryOnClient        productV1.TryOnClient
	Tx                 db.TxManager
	Grpc               *grpc.Error
	Validation         *validation.Validation
}

type ProductModuleResult struct {
	PublicHandler     productv1.ProductServiceServer
	ManagementHandler productv1.ProductManagementServiceServer
	InternalHandler   productv1.ProductInternalServiceServer
}

func InitProductModule(deps ProductModuleDeps) ProductModuleResult {
	service := productV1.NewService(productV1.ServiceDeps{
		Repository:              deps.ProductRepository,
		RepositoryMapper:        &productDto.RepositoryMapperImpl{},
		CategoryRepository:      deps.CategoryRepository,
		VariantRepository:       deps.VariantRepository,
		VariantRepositoryMapper: &variantDto.RepositoryMapperImpl{},
		TagRepository:           deps.TagRepository,
		Cache:                   deps.Cache,
		TryOnClient:             deps.TryOnClient,
		Tx:                      deps.Tx,
		Grpc:                    deps.Grpc,
	})

	handlerDeps := productV1.HandlerDeps{
		Service:    service,
		Validation: deps.Validation,
		Mapper:     &productDto.HandlerMapperImpl{},
	}

	return ProductModuleResult{
		PublicHandler:     productV1.NewHandler(handlerDeps),
		ManagementHandler: productV1.NewManagementHandler(handlerDeps),
		InternalHandler:   productV1.NewInternalHandler(handlerDeps),
	}
}
