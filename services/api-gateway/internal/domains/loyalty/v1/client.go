package v1

import (
	"context"
	"strconv"
	"strings"
	"time"

	authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/http"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/utils/converter"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Client interface {
	GetPointsBalance(context.Context, *GetPointsBalanceInput) (*GetPointsBalanceResult, error)
	GetPointHistory(context.Context, *GetPointHistoryInput) (*GetPointHistoryResult, error)
	EarnPoints(context.Context, *EarnPointsInput) (*EarnPointsResult, error)
	RedeemPoints(context.Context, *RedeemPointsInput) (*RedeemPointsResult, error)
	RefundPoints(context.Context, *RefundPointsInput) (*RefundPointsResult, error)
	AdjustPoints(context.Context, *AdjustPointsInput) (*AdjustPointsResult, error)
}

type ClientDeps struct {
	Cc       grpc.ClientConnInterface
	Mapper   ClientMapper
	Timeout  ClientTimeoutConfig
	TimeWait ClientTimeWaitConfig
	Logger   *logger.Logger
}

type client struct {
	loyalty    authv1.LoyaltyServiceClient
	management authv1.LoyaltyManagementServiceClient
	mapper     ClientMapper
	timeout    ClientTimeoutConfig
	timeWait   ClientTimeWaitConfig
	logger     *logger.Logger
}

func NewClient(deps ClientDeps) Client {
	return &client{
		loyalty:    authv1.NewLoyaltyServiceClient(deps.Cc),
		management: authv1.NewLoyaltyManagementServiceClient(deps.Cc),
		mapper:     deps.Mapper,
		timeout:    deps.Timeout,
		timeWait:   deps.TimeWait,
		logger:     deps.Logger,
	}
}

func (c *client) GetPointsBalance(ctx context.Context, input *GetPointsBalanceInput) (*GetPointsBalanceResult, error) {
	var resp *authv1.GetPointsBalanceResponse

	err := c.grpcCall(ctx, c.timeout.GetPointsBalance, c.timeWait.GetPointsBalance, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.loyalty.GetPointsBalance(grpcCtx, c.mapper.ToGetPointsBalanceRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, c.nilResponseError()
	}

	return c.mapper.ToGetPointsBalanceResult(resp), nil
}

func (c *client) GetPointHistory(ctx context.Context, input *GetPointHistoryInput) (*GetPointHistoryResult, error) {
	var resp *authv1.GetPointHistoryResponse

	err := c.grpcCall(ctx, c.timeout.GetPointHistory, c.timeWait.GetPointHistory, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.loyalty.GetPointHistory(grpcCtx, c.mapper.ToGetPointHistoryRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, c.nilResponseError()
	}

	return c.mapper.ToGetPointHistoryResult(resp), nil
}

func (c *client) EarnPoints(ctx context.Context, input *EarnPointsInput) (*EarnPointsResult, error) {
	var resp *authv1.EarnPointsResponse

	err := c.grpcCall(ctx, c.timeout.EarnPoints, c.timeWait.EarnPoints, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.loyalty.EarnPoints(grpcCtx, c.mapper.ToEarnPointsRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, c.nilResponseError()
	}

	return c.mapper.ToEarnPointsResult(resp), nil
}

func (c *client) RedeemPoints(ctx context.Context, input *RedeemPointsInput) (*RedeemPointsResult, error) {
	var resp *authv1.RedeemPointsResponse

	err := c.grpcCall(ctx, c.timeout.RedeemPoints, c.timeWait.RedeemPoints, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.loyalty.RedeemPoints(grpcCtx, c.mapper.ToRedeemPointsRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, c.nilResponseError()
	}

	return c.mapper.ToRedeemPointsResult(resp), nil
}

func (c *client) RefundPoints(ctx context.Context, input *RefundPointsInput) (*RefundPointsResult, error) {
	var resp *authv1.RefundPointsResponse

	err := c.grpcCall(ctx, c.timeout.RefundPoints, c.timeWait.RefundPoints, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.loyalty.RefundPoints(grpcCtx, c.mapper.ToRefundPointsRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, c.nilResponseError()
	}

	return c.mapper.ToRefundPointsResult(resp), nil
}

func (c *client) AdjustPoints(ctx context.Context, input *AdjustPointsInput) (*AdjustPointsResult, error) {
	var resp *authv1.AdjustPointsResponse

	err := c.grpcCall(ctx, c.timeout.AdjustPoints, c.timeWait.AdjustPoints, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.AdjustPoints(grpcCtx, c.mapper.ToAdjustPointsRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, c.nilResponseError()
	}

	return c.mapper.ToAdjustPointsResult(resp), nil
}

func (c *client) nilResponseError() error {
	return http.New().
		InternalServerError().
		WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").
		AsError()
}

func (c *client) grpcCall(ctx context.Context, timeout, timeWait time.Duration, call func(context.Context) error) error {
	grpcCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	maxRetries := 3
	var err error

	for i := range maxRetries {
		err = call(grpcCtx)
		if err == nil {
			return nil
		}

		st, _ := status.FromError(err)
		if st.Code() != codes.Unavailable && st.Code() != codes.DeadlineExceeded {
			break
		}

		if c.logger != nil {
			c.logger.Info(strings.Join([]string{"Lần gọi loyalty-service thứ ", strconv.Itoa(i + 1), " thất bại, đang thử lại..."}, ""))
		}

		time.Sleep(timeWait)
	}

	code, msg, errDetail := converter.GRPCErrorToHTTP(err)
	httpErr := http.New().
		WithStatusCode(code).
		WithMessage(msg).
		WithErrorDetail(http.ErrorDetail{Field: errDetail})

	if code >= 500 {
		httpErr = httpErr.AsError()
	}

	return httpErr
}
