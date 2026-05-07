package v1

import (
	"context"
	"time"

	cartv1 "github.com/Baocq711/be-dacn/shared/pb/cart/v1"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Client interface {
	GetCartForCheckout(context.Context, *GetCartForCheckoutRequest) (*GetCartForCheckoutResponse, error)
	ClearCartAfterCheckout(context.Context, *ClearCartAfterCheckoutRequest) error
}

type client struct {
	cart cartv1.CartInternalServiceClient
}

func NewClient(cc *grpc.ClientConn) Client {
	return &client{
		cart: cartv1.NewCartInternalServiceClient(cc),
	}
}

func (c *client) GetCartForCheckout(ctx context.Context, request *GetCartForCheckoutRequest) (*GetCartForCheckoutResponse, error) {
	response, err := c.cart.GetCartForCheckout(ctx, &cartv1.GetCartForCheckoutRequest{
		CartId: request.CartId.String(),
		UserId: request.UserId.String(),
	})
	if err != nil {
		return nil, ErrGetCartForCheckoutFailed
	}

	cartDetail := response.GetCartDetail()
	if cartDetail == nil {
		return nil, ErrInvalidCartResponse
	}

	cart := cartDetail.GetCart()
	if cart == nil {
		return nil, ErrInvalidCartResponse
	}

	cartId, err := uuid.Parse(cart.GetCartId())
	if err != nil {
		return nil, ErrInvalidCartResponse
	}

	cartUserId, err := uuid.Parse(cart.GetUserId())
	if err != nil {
		return nil, ErrInvalidCartResponse
	}

	items := make([]*CartItem, 0, len(cartDetail.GetCartItems()))
	for _, item := range cartDetail.GetCartItems() {
		if item == nil {
			return nil, ErrInvalidCartResponse
		}

		cartItemId, err := uuid.Parse(item.GetCartItemId())
		if err != nil {
			return nil, ErrInvalidCartResponse
		}

		itemCartId, err := uuid.Parse(item.GetCartId())
		if err != nil {
			return nil, ErrInvalidCartResponse
		}

		variantId, err := uuid.Parse(item.GetVariantId())
		if err != nil {
			return nil, ErrInvalidCartResponse
		}

		items = append(items, &CartItem{
			CartItemId: cartItemId,
			CartId:     itemCartId,
			VariantId:  variantId,
			Quantity:   item.GetQuantity(),
			CreatedAt:  timestampToTime(item.GetCreatedAt()),
			UpdatedAt:  timestampToTime(item.GetUpdatedAt()),
		})
	}

	return &GetCartForCheckoutResponse{
		CartDetail: &CartDetail{
			Cart: &Cart{
				CartId:    cartId,
				UserId:    cartUserId,
				Name:      cart.GetName(),
				CreatedAt: timestampToTime(cart.GetCreatedAt()),
				UpdatedAt: timestampToTime(cart.GetUpdatedAt()),
			},
			CartItems: items,
		},
	}, nil
}

func (c *client) ClearCartAfterCheckout(ctx context.Context, request *ClearCartAfterCheckoutRequest) error {
	_, err := c.cart.ClearCartAfterCheckout(ctx, &cartv1.ClearCartAfterCheckoutRequest{
		CartId: request.CartId.String(),
		UserId: request.UserId.String(),
	})
	if err != nil {
		return ErrClearCartAfterCheckoutFailed
	}
	return nil
}

func timestampToTime(value *timestamppb.Timestamp) time.Time {
	if value == nil {
		return time.Time{}
	}
	return value.AsTime()
}
