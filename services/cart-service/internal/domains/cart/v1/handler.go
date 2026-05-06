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
	request := h.mapper.ToAddToCartRequest(msg)
	if err := h.validation.Parse(ctx, request); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	input := h.mapper.ToAddToCartInput(request)
	response, err := h.service.AddToCart(ctx, input, md)
	if err != nil {
		return nil, err
	}

	return h.mapper.ToAddToCartResponse(response), nil
}

func (h *handler) GetCart(ctx context.Context, msg *cartv1.GetCartRequest) (*cartv1.GetCartResponse, error) {
	request := h.mapper.ToGetCartRequest(msg)
	if err := h.validation.Parse(ctx, request); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	input := h.mapper.ToGetCartInput(request)
	response, err := h.service.GetCart(ctx, input, md)
	if err != nil {
		return nil, err
	}

	return h.mapper.ToGetCartResponse(response), nil
}

func (h *handler) GetAllCarts(ctx context.Context, msg *cartv1.GetAllCartsRequest) (*cartv1.GetAllCartsResponse, error) {
	request := h.mapper.ToGetAllCartsRequest(msg)
	if err := h.validation.Parse(ctx, request); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	input := h.mapper.ToGetAllCartsInput(request)
	response, err := h.service.GetAllCarts(ctx, input, md)
	if err != nil {
		return nil, err
	}

	return h.mapper.ToGetAllCartsResponse(response), nil
}

func (h *handler) UpdateCartItem(ctx context.Context, msg *cartv1.UpdateCartItemRequest) (*cartv1.UpdateCartItemResponse, error) {
	request := h.mapper.ToUpdateCartItemRequest(msg)
	if err := h.validation.Parse(ctx, request); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	input := h.mapper.ToUpdateCartItemInput(request)
	response, err := h.service.UpdateCartItem(ctx, input, md)
	if err != nil {
		return nil, err
	}

	return h.mapper.ToUpdateCartItemResponse(response), nil
}

func (h *handler) RemoveFromCart(ctx context.Context, msg *cartv1.RemoveFromCartRequest) (*emptypb.Empty, error) {
	request := h.mapper.ToRemoveFromCartRequest(msg)
	if err := h.validation.Parse(ctx, request); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	input := h.mapper.ToRemoveFromCartInput(request)
	if err := h.service.RemoveFromCart(ctx, input, md); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (h *handler) ClearCart(ctx context.Context, msg *cartv1.ClearCartRequest) (*emptypb.Empty, error) {
	request := h.mapper.ToClearCartRequest(msg)
	if err := h.validation.Parse(ctx, request); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	input := h.mapper.ToClearCartInput(request)
	if err := h.service.ClearCart(ctx, input, md); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (h *internalHandler) GetCartForCheckout(ctx context.Context, msg *cartv1.GetCartForCheckoutRequest) (*cartv1.GetCartForCheckoutResponse, error) {
	request := h.mapper.ToGetCartForCheckoutRequest(msg)
	if err := h.validation.Parse(ctx, request); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	input := h.mapper.ToGetCartForCheckoutInput(request)
	response, err := h.service.GetCartForCheckout(ctx, input, md)
	if err != nil {
		return nil, err
	}

	return h.mapper.ToGetCartForCheckoutResponse(response), nil
}

func (h *internalHandler) ClearCartAfterCheckout(ctx context.Context, msg *cartv1.ClearCartAfterCheckoutRequest) (*emptypb.Empty, error) {
	request := h.mapper.ToClearCartAfterCheckoutRequest(msg)
	if err := h.validation.Parse(ctx, request); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	input := h.mapper.ToClearCartAfterCheckoutInput(request)
	if err := h.service.ClearCartAfterCheckout(ctx, input, md); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
