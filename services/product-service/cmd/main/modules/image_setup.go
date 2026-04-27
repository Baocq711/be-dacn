package modules

import (
	imageV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/image/v1"
	imageDto "github.com/Baocq711/be-dacn/product-service/internal/domains/image/v1/dto"
	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/cloudinary"
	grpcError "github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type ImageModuleDeps struct {
	Cloudinary *cloudinary.Client
	Grpc       *grpcError.Error
	Validation *validation.Validation
}

func InitImageModule(deps ImageModuleDeps) productv1.ImageServiceServer {
	service := imageV1.NewService(imageV1.ServiceDeps{
		Cloudinary: deps.Cloudinary,
		Grpc:       deps.Grpc,
	})

	handler := imageV1.NewHandler(imageV1.HandlerDeps{
		ImageService: service,
		Validation:   deps.Validation,
		Mapper:       &imageDto.HandlerMapperImpl{},
	})

	return handler
}
