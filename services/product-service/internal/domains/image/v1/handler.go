package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/image/v1/dto"
	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"google.golang.org/protobuf/types/known/emptypb"
)

type HandlerDeps struct {
	Service Service

	Validation *validation.Validation
	Mapper     dto.HandlerMapper
}

type handler struct {
	productv1.UnimplementedImageServiceServer

	service Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewHandler(deps HandlerDeps) productv1.ImageServiceServer {
	return &handler{
		service: deps.Service,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *handler) UploadImages(ctx context.Context, msg *productv1.UploadImagesRequest) (*productv1.UploadImagesResponse, error) {
	req := h.mapper.ToUploadImagesRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.UploadImages(ctx, h.mapper.ToUploadImagesInput(req), md)
	return h.mapper.ToUploadImagesResponse(res), err
}

func (h *handler) DeleteImages(ctx context.Context, msg *productv1.DeleteImagesRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToDeleteImagesRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	err = h.service.DeleteImages(ctx, h.mapper.ToDeleteImagesInput(req), md)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
