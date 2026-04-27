package modules

import (
	productV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/product/v1"
	reviewV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/review/v1"
	reviewDto "github.com/Baocq711/be-dacn/product-service/internal/domains/review/v1/dto"
	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type ReviewModuleDeps struct {
	ReviewRepository  reviewV1.Repository
	ProductRepository productV1.Repository
	Grpc              *grpc.Error
	Validation        *validation.Validation
}

type ReviewModuleResult struct {
	PublicHandler     productv1.ReviewServiceServer
	ManagementHandler productv1.ReviewManagementServiceServer
}

func InitReviewModule(deps ReviewModuleDeps) ReviewModuleResult {
	service := reviewV1.NewService(reviewV1.ServiceDeps{
		ReviewRepository:  deps.ReviewRepository,
		ProductRepository: deps.ProductRepository,
		Grpc:              deps.Grpc,
	})

	handlerDeps := reviewV1.HandlerDeps{
		ReviewService: service,
		Validation:    deps.Validation,
		Mapper:        &reviewDto.HandlerMapperImpl{},
	}

	return ReviewModuleResult{
		PublicHandler:     reviewV1.NewHandler(handlerDeps),
		ManagementHandler: reviewV1.NewManagementHandler(handlerDeps),
	}
}
