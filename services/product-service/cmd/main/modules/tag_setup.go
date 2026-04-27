package modules

import (
	productV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/product/v1"
	tagV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/tag/v1"
	tagDto "github.com/Baocq711/be-dacn/product-service/internal/domains/tag/v1/dto"
	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type TagModuleDeps struct {
	TagRepository     tagV1.Repository
	ProductRepository productV1.Repository
	Grpc              *grpc.Error
	Validation        *validation.Validation
}

type TagModuleResult struct {
	PublicHandler     productv1.TagServiceServer
	ManagementHandler productv1.TagManagementServiceServer
}

func InitTagModule(deps TagModuleDeps) TagModuleResult {
	service := tagV1.NewService(tagV1.ServiceDeps{
		TagRepository:     deps.TagRepository,
		ProductRepository: deps.ProductRepository,
		Grpc:              deps.Grpc,
	})

	handlerDeps := tagV1.HandlerDeps{
		TagService: service,
		Validation: deps.Validation,
		Mapper:     &tagDto.HandlerMapperImpl{},
	}

	return TagModuleResult{
		PublicHandler:     tagV1.NewHandler(handlerDeps),
		ManagementHandler: tagV1.NewManagementHandler(handlerDeps),
	}
}
