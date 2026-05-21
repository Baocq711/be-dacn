package v1

import (
	"context"

	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Client interface {
	ValidatePromotion(context.Context, *ValidatePromotionRequest) (*ValidatePromotionResponse, error)
	RecordPromotionUsage(context.Context, *RecordPromotionUsageRequest) error
}

type client struct {
	promotion         productv1.PromotionServiceClient
	internalPromotion productv1.PromotionInternalServiceClient
}

func NewClient(conn *grpc.ClientConn) Client {
	return &client{
		promotion:         productv1.NewPromotionServiceClient(conn),
		internalPromotion: productv1.NewPromotionInternalServiceClient(conn),
	}
}

func (c *client) ValidatePromotion(ctx context.Context, request *ValidatePromotionRequest) (*ValidatePromotionResponse, error) {
	items := make([]*productv1.ValidatePromotionRequest_OrderItem, 0, len(request.Items))
	for _, item := range request.Items {
		if item == nil || item.ProductId == uuid.Nil || item.VariantId == uuid.Nil || item.Quantity <= 0 || item.UnitPrice < 0 {
			return nil, ErrInvalidPromotionResponse
		}
		items = append(items, &productv1.ValidatePromotionRequest_OrderItem{
			ProductId: item.ProductId.String(),
			VariantId: item.VariantId.String(),
			Quantity:  item.Quantity,
			UnitPrice: item.UnitPrice,
		})
	}

	var promotionId *string
	if request.PromotionId != nil {
		value := request.PromotionId.String()
		promotionId = &value
	}

	response, err := c.promotion.ValidatePromotion(ctx, &productv1.ValidatePromotionRequest{
		CouponCode:  request.CouponCode,
		PromotionId: promotionId,
		UserId:      request.UserId.String(),
		Items:       items,
	})
	if err != nil {
		// Promotion-service returns NotFound/FailedPrecondition/InvalidArgument
		// when the coupon itself is unusable (missing, expired, limit hit, min
		// order not met, …). Propagate the gRPC status so the caller can
		// translate the reason straight to the end user.
		if st, ok := status.FromError(err); ok {
			switch st.Code() {
			case codes.NotFound, codes.FailedPrecondition, codes.InvalidArgument:
				return nil, err
			}
		}
		return nil, ErrValidatePromotionFailed
	}

	var parsedPromotionId *uuid.UUID
	if response.GetPromotionId() != "" {
		value, err := uuid.Parse(response.GetPromotionId())
		if err != nil {
			return nil, ErrInvalidPromotionResponse
		}
		parsedPromotionId = &value
	}

	return &ValidatePromotionResponse{
		PromotionId:    parsedPromotionId,
		DiscountAmount: response.GetDiscountAmount(),
	}, nil
}

func (c *client) RecordPromotionUsage(ctx context.Context, request *RecordPromotionUsageRequest) error {
	if request.PromotionId == uuid.Nil || request.UserId == uuid.Nil || request.OrderId == uuid.Nil || request.DiscountAmount <= 0 {
		return ErrInvalidPromotionResponse
	}

	_, err := c.internalPromotion.RecordPromotionUsage(ctx, &productv1.RecordPromotionUsageRequest{
		PromotionId:    request.PromotionId.String(),
		UserId:         request.UserId.String(),
		OrderId:        request.OrderId.String(),
		DiscountAmount: request.DiscountAmount,
	})
	if err != nil {
		// FailedPrecondition from product-service signals that a usage
		// limit (global or per-user) was hit. Surface it as a typed
		// error so order-service can return a user-friendly message
		// instead of a generic "ghi nhận thất bại".
		if st, ok := status.FromError(err); ok && st.Code() == codes.FailedPrecondition {
			return ErrPromotionLimitExceeded
		}
		return ErrRecordPromotionUsageFailed
	}
	return nil
}
