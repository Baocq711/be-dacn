package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/auth-service/internal/domains/wishlist/v1/dto"
	authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"google.golang.org/protobuf/types/known/emptypb"
)

type HandlerDeps struct {
	WishlistService Service

	Validation *validation.Validation
	Mapper     dto.HandlerMapper
}

type handler struct {
	authv1.UnimplementedWishlistServiceServer

	wishlistService Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewHandler(deps HandlerDeps) authv1.WishlistServiceServer {
	return &handler{
		wishlistService: deps.WishlistService,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *handler) GetWishlist(ctx context.Context, msg *authv1.GetWishlistRequest) (*authv1.GetWishlistResponse, error) {
	req := h.mapper.ToGetWishlistRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.wishlistService.GetWishlist(ctx, h.mapper.ToGetWishlistInput(req), md)
	return h.mapper.ToGetWishlistResponse(res), err
}

func (h *handler) AddToWishlist(ctx context.Context, msg *authv1.AddToWishlistRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToAddToWishlistRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	err = h.wishlistService.AddToWishlist(ctx, h.mapper.ToAddToWishlistInput(req), md)
	return &emptypb.Empty{}, err
}

func (h *handler) RemoveFromWishlist(ctx context.Context, msg *authv1.RemoveFromWishlistRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToRemoveFromWishlistRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	err = h.wishlistService.RemoveFromWishlist(ctx, h.mapper.ToRemoveFromWishlistInput(req), md)
	return &emptypb.Empty{}, err
}
