package modules

import (
	categoryV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/category/v1"
	categoryDto "github.com/Baocq711/be-dacn/product-service/internal/domains/category/v1/dto"
	"github.com/Baocq711/be-dacn/product-service/internal/platform/cache"
	"github.com/Baocq711/be-dacn/product-service/internal/platform/db"
	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type CategoryModuleDeps struct {
	CategoryRepository categoryV1.Repository
	Cache              *cache.CategoryCache
	Tx                 db.TxManager
	Grpc               *grpc.Error
	Validation         *validation.Validation
}

type CategoryModuleResult struct {
	PublicHandler     productv1.CategoryServiceServer
	ManagementHandler productv1.CategoryManagementServiceServer
}

func InitCategoryModule(deps CategoryModuleDeps) CategoryModuleResult {
	service := categoryV1.NewService(categoryV1.ServiceDeps{
		Repository:       deps.CategoryRepository,
		RepositoryMapper: &categoryDto.RepositoryMapperImpl{},
		Cache:            deps.Cache,
		Tx:               deps.Tx,
		Grpc:             deps.Grpc,
	})

	handlerDeps := categoryV1.HandlerDeps{
		Service:    service,
		Validation: deps.Validation,
		Mapper:     &categoryDto.HandlerMapperImpl{},
	}

	return CategoryModuleResult{
		PublicHandler:     categoryV1.NewHandler(handlerDeps),
		ManagementHandler: categoryV1.NewManagementHandler(handlerDeps),
	}
}
