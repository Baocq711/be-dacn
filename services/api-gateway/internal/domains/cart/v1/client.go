package v1

import (
	"context"
	"strconv"
	"strings"
	"time"

	cartv1 "github.com/Baocq711/be-dacn/shared/pb/cart/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/http"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/utils/converter"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Client interface {
	AddToCart(context.Context, *AddToCartInput) (*AddToCartResult, error)
	GetCart(context.Context, *GetCartInput) (*GetCartResult, error)
	GetAllCarts(context.Context, *GetAllCartsInput) (*GetAllCartsResult, error)
	UpdateCartItem(context.Context, *UpdateCartItemInput) (*UpdateCartItemResult, error)
	RemoveFromCart(context.Context, *RemoveFromCartInput) error
	ClearCart(context.Context, *ClearCartInput) error
}

type ClientDeps struct {
	Cc       grpc.ClientConnInterface
	Mapper   ClientMapper
	Timeout  ClientTimeoutConfig
	TimeWait ClientTimeWaitConfig
	Logger   *logger.Logger
}

type client struct {
	client   cartv1.CartServiceClient
	mapper   ClientMapper
	timeout  ClientTimeoutConfig
	timeWait ClientTimeWaitConfig
	logger   *logger.Logger
}

func NewClient(deps ClientDeps) Client {
	return &client{client: cartv1.NewCartServiceClient(deps.Cc), mapper: deps.Mapper, timeout: deps.Timeout, timeWait: deps.TimeWait, logger: deps.Logger}
}

func (c *client) AddToCart(ctx context.Context, input *AddToCartInput) (*AddToCartResult, error) {
	var resp *cartv1.AddToCartResponse
	err := c.grpcCall(ctx, c.timeout.AddToCart, c.timeWait.AddToCart, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.client.AddToCart(grpcCtx, c.mapper.ToAddToCartRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetCartItem() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToAddToCartResult(resp), nil
}

func (c *client) GetCart(ctx context.Context, input *GetCartInput) (*GetCartResult, error) {
	var resp *cartv1.GetCartResponse
	err := c.grpcCall(ctx, c.timeout.GetCart, c.timeWait.GetCart, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.client.GetCart(grpcCtx, c.mapper.ToGetCartRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetCartDetail() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToGetCartResult(resp), nil
}

func (c *client) GetAllCarts(ctx context.Context, input *GetAllCartsInput) (*GetAllCartsResult, error) {
	var resp *cartv1.GetAllCartsResponse
	err := c.grpcCall(ctx, c.timeout.GetAllCarts, c.timeWait.GetAllCarts, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.client.GetAllCarts(grpcCtx, c.mapper.ToGetAllCartsRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToGetAllCartsResult(resp), nil
}

func (c *client) UpdateCartItem(ctx context.Context, input *UpdateCartItemInput) (*UpdateCartItemResult, error) {
	var resp *cartv1.UpdateCartItemResponse
	err := c.grpcCall(ctx, c.timeout.UpdateCartItem, c.timeWait.UpdateCartItem, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.client.UpdateCartItem(grpcCtx, c.mapper.ToUpdateCartItemRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetCartItem() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToUpdateCartItemResult(resp), nil
}

func (c *client) RemoveFromCart(ctx context.Context, input *RemoveFromCartInput) error {
	return c.grpcCall(ctx, c.timeout.RemoveFromCart, c.timeWait.RemoveFromCart, func(grpcCtx context.Context) error {
		_, err := c.client.RemoveFromCart(grpcCtx, c.mapper.ToRemoveFromCartRequest(input))
		return err
	})
}

func (c *client) ClearCart(ctx context.Context, input *ClearCartInput) error {
	return c.grpcCall(ctx, c.timeout.ClearCart, c.timeWait.ClearCart, func(grpcCtx context.Context) error {
		_, err := c.client.ClearCart(grpcCtx, c.mapper.ToClearCartRequest(input))
		return err
	})
}

func (c *client) nilResponseError() error {
	return http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").AsError()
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
			c.logger.Info(strings.Join([]string{"Lần gọi cart-service thứ ", strconv.Itoa(i + 1), " thất bại, đang thử lại..."}, ""))
		}
		time.Sleep(timeWait)
	}

	code, msg, errDetail := converter.GRPCErrorToHTTP(err)
	httpErr := http.New().WithStatusCode(code).WithMessage(msg).WithErrorDetail(http.ErrorDetail{Field: errDetail})
	if code >= 500 {
		httpErr = httpErr.AsError()
	}
	return httpErr
}

var _ = emptypb.Empty{}
