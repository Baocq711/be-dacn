package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/cart-service/internal/domains/cart/v1/dto"
	cartv1 "github.com/Baocq711/be-dacn/shared/pb/cart/v1"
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
	cartv1.UnimplementedCartServiceServer

	service Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

type internalHandler struct {
	cartv1.UnimplementedCartInternalServiceServer

	service Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewHandler(deps HandlerDeps) cartv1.CartServiceServer {
	return &handler{
		service:    deps.Service,
		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func NewInternalHandler(deps HandlerDeps) cartv1.CartInternalServiceServer {
	return &internalHandler{
		service:    deps.Service,
		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *handler) AddToCart(ctx context.Context, msg *cartv1.AddToCartRequest) (*cartv1.AddToCartResponse, error) {
	req := h.mapper.ToAddToCartRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.AddToCart(ctx, h.mapper.ToAddToCartInput(req), md)
	return h.mapper.ToAddToCartResponse(res), err
}

func (h *handler) GetCart(ctx context.Context, msg *cartv1.GetCartRequest) (*cartv1.GetCartResponse, error) {
	req := h.mapper.ToGetCartRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetCart(ctx, h.mapper.ToGetCartInput(req), md)
	return h.mapper.ToGetCartResponse(res), err
}

func (h *handler) GetAllCarts(ctx context.Context, msg *cartv1.GetAllCartsRequest) (*cartv1.GetAllCartsResponse, error) {
	req := h.mapper.ToGetAllCartsRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetAllCarts(ctx, h.mapper.ToGetAllCartsInput(req), md)
	return h.mapper.ToGetAllCartsResponse(res), err
}

func (h *handler) UpdateCartItem(ctx context.Context, msg *cartv1.UpdateCartItemRequest) (*cartv1.UpdateCartItemResponse, error) {
	req := h.mapper.ToUpdateCartItemRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.UpdateCartItem(ctx, h.mapper.ToUpdateCartItemInput(req), md)
	return h.mapper.ToUpdateCartItemResponse(res), err
}

func (h *handler) RemoveFromCart(ctx context.Context, msg *cartv1.RemoveFromCartRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToRemoveFromCartRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	err = h.service.RemoveFromCart(ctx, h.mapper.ToRemoveFromCartInput(req), md)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (h *handler) ClearCart(ctx context.Context, msg *cartv1.ClearCartRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToClearCartRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	err = h.service.ClearCart(ctx, h.mapper.ToClearCartInput(req), md)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (h *internalHandler) GetCartForCheckout(ctx context.Context, msg *cartv1.GetCartForCheckoutRequest) (*cartv1.GetCartForCheckoutResponse, error) {
	req := h.mapper.ToGetCartForCheckoutRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	res, err := h.service.GetCartForCheckout(ctx, h.mapper.ToGetCartForCheckoutInput(req))
	return h.mapper.ToGetCartForCheckoutResponse(res), err
}

func (h *internalHandler) ClearCartAfterCheckout(ctx context.Context, msg *cartv1.ClearCartAfterCheckoutRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToClearCartAfterCheckoutRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	err = h.service.ClearCartAfterCheckout(ctx, h.mapper.ToClearCartAfterCheckoutInput(req))
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
