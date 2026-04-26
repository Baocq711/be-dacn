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
	GetWishlist(ctx context.Context, input *GetWishlistInput) (*GetWishlistResult, error)
	AddToWishlist(ctx context.Context, input *AddToWishlistInput) error
	RemoveFromWishlist(ctx context.Context, input *RemoveFromWishlistInput) error
}

type ClientDeps struct {
	Cc       grpc.ClientConnInterface
	Mapper   ClientMapper
	Timeout  ClientTimeoutConfig
	TimeWait ClientTimeWaitConfig
	Logger   *logger.Logger
}

type client struct {
	client   authv1.WishlistServiceClient
	mapper   ClientMapper
	timeout  ClientTimeoutConfig
	timeWait ClientTimeWaitConfig
	logger   *logger.Logger
}

func NewClient(deps ClientDeps) Client {
	return &client{
		client:   authv1.NewWishlistServiceClient(deps.Cc),
		mapper:   deps.Mapper,
		timeout:  deps.Timeout,
		timeWait: deps.TimeWait,
		logger:   deps.Logger,
	}
}

func (c *client) GetWishlist(ctx context.Context, input *GetWishlistInput) (*GetWishlistResult, error) {
	var resp *authv1.GetWishlistResponse
	err := c.grpcCall(ctx, c.timeout.GetWishlist, c.timeWait.GetWishlist, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.client.GetWishlist(grpcCtx, c.mapper.ToGetWishlistRequest(input))
		return err
	})

	if err != nil {
		code, msg, errDetail := converter.GRPCErrorToHTTP(err)
		return nil, http.New().WithStatusCode(code).WithMessage(msg).WithErrorDetail(http.ErrorDetail{Field: errDetail})
	}

	if resp == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").AsError()
	}

	return c.mapper.ToGetWishlistResult(resp), nil
}

func (c *client) AddToWishlist(ctx context.Context, input *AddToWishlistInput) error {
	err := c.grpcCall(ctx, c.timeout.AddToWishlist, c.timeWait.AddToWishlist, func(grpcCtx context.Context) error {
		_, err := c.client.AddToWishlist(grpcCtx, c.mapper.ToAddToWishlistRequest(input))
		return err
	})
	if err != nil {
		return err
	}
	return nil
}

func (c *client) RemoveFromWishlist(ctx context.Context, input *RemoveFromWishlistInput) error {
	err := c.grpcCall(ctx, c.timeout.RemoveFromWishlist, c.timeWait.RemoveFromWishlist, func(grpcCtx context.Context) error {
		_, err := c.client.RemoveFromWishlist(grpcCtx, c.mapper.ToRemoveFromWishlistRequest(input))
		return err
	})
	if err != nil {
		return err
	}
	return nil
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

		c.logger.Info(strings.Join([]string{"Lần gọi thứ ", strconv.Itoa(i + 1), " thất bại, đang thử lại..."}, ""))
		time.Sleep(timeWait)
	}

	code, msg, errDetail := converter.GRPCErrorToHTTP(err)
	return http.New().WithStatusCode(code).WithMessage(msg).WithErrorDetail(http.ErrorDetail{Field: errDetail})
}
