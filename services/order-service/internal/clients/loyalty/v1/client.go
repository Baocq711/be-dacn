package v1

import (
	"context"

	authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"
	"github.com/google/uuid"
	"google.golang.org/grpc"
)

type Client interface {
	EarnPoints(context.Context, *EarnPointsRequest) (*EarnPointsResponse, error)
	RefundPoints(context.Context, *RefundPointsRequest) (*RefundPointsResponse, error)
}

type client struct {
	loyalty authv1.LoyaltyServiceClient
}

func NewClient(conn *grpc.ClientConn) Client {
	return &client{
		loyalty: authv1.NewLoyaltyServiceClient(conn),
	}
}

func (c *client) EarnPoints(ctx context.Context, request *EarnPointsRequest) (*EarnPointsResponse, error) {
	if request == nil || request.UserId == uuid.Nil || request.Points <= 0 {
		return nil, ErrEarnPointsFailed
	}

	refType := request.ReferenceType
	refId := request.ReferenceId.String()
	desc := request.Description

	req := &authv1.EarnPointsRequest{
		UserId: request.UserId.String(),
		Points: request.Points,
	}
	if refType != "" {
		req.ReferenceType = &refType
	}
	if request.ReferenceId != uuid.Nil {
		req.ReferenceId = &refId
	}
	if desc != "" {
		req.Description = &desc
	}

	resp, err := c.loyalty.EarnPoints(ctx, req)
	if err != nil {
		return nil, ErrEarnPointsFailed
	}

	return &EarnPointsResponse{BalanceAfter: resp.GetBalanceAfter()}, nil
}

func (c *client) RefundPoints(ctx context.Context, request *RefundPointsRequest) (*RefundPointsResponse, error) {
	if request == nil || request.UserId == uuid.Nil || request.ReferenceType == "" || request.ReferenceId == uuid.Nil {
		return nil, ErrRefundPointsFailed
	}

	resp, err := c.loyalty.RefundPoints(ctx, &authv1.RefundPointsRequest{
		UserId:        request.UserId.String(),
		ReferenceType: request.ReferenceType,
		ReferenceId:   request.ReferenceId.String(),
	})
	if err != nil {
		return nil, ErrRefundPointsFailed
	}

	return &RefundPointsResponse{BalanceAfter: resp.GetBalanceAfter()}, nil
}
