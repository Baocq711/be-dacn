package v1

import (
	"context"
	"strconv"
	"strings"
	"time"

	orderv1 "github.com/Baocq711/be-dacn/shared/pb/order/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/http"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/utils/converter"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Client interface {
	CreateOrder(context.Context, *CreateOrderInput) (*CreateOrderResult, error)
	CreateExchangeOrder(context.Context, *CreateExchangeOrderInput) (*CreateExchangeOrderResult, error)
	CreateReturnOrder(context.Context, *CreateReturnOrderInput) (*CreateReturnOrderResult, error)
	GetOrder(context.Context, *GetOrderInput) (*GetOrderResult, error)
	GetOrderForManagement(context.Context, *GetOrderInput) (*GetOrderResult, error)
	GetOrderRelationsByOrderId(context.Context, *GetOrderRelationsByOrderIdInput) (*GetOrderRelationsByOrderIdResult, error)
	GetOrderRelationsByOrderIdForManagement(context.Context, *GetOrderRelationsByOrderIdInput) (*GetOrderRelationsByOrderIdResult, error)
	ListMyOrders(context.Context, *ListMyOrdersInput) (*ListMyOrdersResult, error)
	CancelOrder(context.Context, *CancelOrderInput) (*CancelOrderResult, error)
	ListOrders(context.Context, *ListOrdersInput) (*ListOrdersResult, error)
	UpdateOrderStatus(context.Context, *UpdateOrderStatusInput) (*UpdateOrderStatusResult, error)
	SoftDeleteOrder(context.Context, *SoftDeleteOrderInput) (*SoftDeleteOrderResult, error)
	RestoreOrder(context.Context, *RestoreOrderInput) (*RestoreOrderResult, error)
}

type ClientDeps struct {
	Cc       grpc.ClientConnInterface
	Mapper   ClientMapper
	Timeout  ClientTimeoutConfig
	TimeWait ClientTimeWaitConfig
	Logger   *logger.Logger
}

type client struct {
	public     orderv1.OrderServiceClient
	management orderv1.OrderManagementServiceClient
	mapper     ClientMapper
	timeout    ClientTimeoutConfig
	timeWait   ClientTimeWaitConfig
	logger     *logger.Logger
}

func NewClient(deps ClientDeps) Client {
	return &client{public: orderv1.NewOrderServiceClient(deps.Cc), management: orderv1.NewOrderManagementServiceClient(deps.Cc), mapper: deps.Mapper, timeout: deps.Timeout, timeWait: deps.TimeWait, logger: deps.Logger}
}

func (c *client) CreateOrder(ctx context.Context, input *CreateOrderInput) (*CreateOrderResult, error) {
	var resp *orderv1.CreateOrderResponse
	err := c.grpcCall(ctx, c.timeout.CreateOrder, c.timeWait.CreateOrder, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.CreateOrder(grpcCtx, c.mapper.ToCreateOrderRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetOrderDetail() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToCreateOrderResult(resp), nil
}

func (c *client) CreateExchangeOrder(ctx context.Context, input *CreateExchangeOrderInput) (*CreateExchangeOrderResult, error) {
	var resp *orderv1.CreateExchangeOrderResponse
	err := c.grpcCall(ctx, c.timeout.CreateExchangeOrder, c.timeWait.CreateExchangeOrder, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.CreateExchangeOrder(grpcCtx, c.mapper.ToCreateExchangeOrderRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetOrderDetail() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToCreateExchangeOrderResult(resp), nil
}

func (c *client) CreateReturnOrder(ctx context.Context, input *CreateReturnOrderInput) (*CreateReturnOrderResult, error) {
	var resp *orderv1.CreateReturnOrderResponse
	err := c.grpcCall(ctx, c.timeout.CreateReturnOrder, c.timeWait.CreateReturnOrder, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.CreateReturnOrder(grpcCtx, c.mapper.ToCreateReturnOrderRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetOrderDetail() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToCreateReturnOrderResult(resp), nil
}

func (c *client) GetOrder(ctx context.Context, input *GetOrderInput) (*GetOrderResult, error) {
	var resp *orderv1.GetOrderResponse
	err := c.grpcCall(ctx, c.timeout.GetOrder, c.timeWait.GetOrder, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.GetOrder(grpcCtx, c.mapper.ToGetOrderRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetOrderDetail() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToGetOrderResult(resp), nil
}

func (c *client) GetOrderForManagement(ctx context.Context, input *GetOrderInput) (*GetOrderResult, error) {
	var resp *orderv1.GetOrderResponse
	err := c.grpcCall(ctx, c.timeout.GetOrder, c.timeWait.GetOrder, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.GetOrder(grpcCtx, c.mapper.ToGetOrderRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetOrderDetail() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToGetOrderResult(resp), nil
}

func (c *client) GetOrderRelationsByOrderId(ctx context.Context, input *GetOrderRelationsByOrderIdInput) (*GetOrderRelationsByOrderIdResult, error) {
	var resp *orderv1.GetOrderRelationsByOrderIdResponse
	err := c.grpcCall(ctx, c.timeout.GetOrderRelationsByOrderId, c.timeWait.GetOrderRelationsByOrderId, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.GetOrderRelationsByOrderId(grpcCtx, c.mapper.ToGetOrderRelationsByOrderIdRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToGetOrderRelationsByOrderIdResult(resp), nil
}

func (c *client) GetOrderRelationsByOrderIdForManagement(ctx context.Context, input *GetOrderRelationsByOrderIdInput) (*GetOrderRelationsByOrderIdResult, error) {
	var resp *orderv1.GetOrderRelationsByOrderIdResponse
	err := c.grpcCall(ctx, c.timeout.GetOrderRelationsByOrderId, c.timeWait.GetOrderRelationsByOrderId, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.GetOrderRelationsByOrderId(grpcCtx, c.mapper.ToGetOrderRelationsByOrderIdRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToGetOrderRelationsByOrderIdResult(resp), nil
}

func (c *client) ListMyOrders(ctx context.Context, input *ListMyOrdersInput) (*ListMyOrdersResult, error) {
	var resp *orderv1.ListMyOrdersResponse
	err := c.grpcCall(ctx, c.timeout.ListMyOrders, c.timeWait.ListMyOrders, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.ListMyOrders(grpcCtx, c.mapper.ToListMyOrdersRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToListMyOrdersResult(resp), nil
}

func (c *client) CancelOrder(ctx context.Context, input *CancelOrderInput) (*CancelOrderResult, error) {
	var resp *orderv1.CancelOrderResponse
	err := c.grpcCall(ctx, c.timeout.CancelOrder, c.timeWait.CancelOrder, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.CancelOrder(grpcCtx, c.mapper.ToCancelOrderRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetOrder() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToCancelOrderResult(resp), nil
}

func (c *client) ListOrders(ctx context.Context, input *ListOrdersInput) (*ListOrdersResult, error) {
	var resp *orderv1.ListOrdersResponse
	err := c.grpcCall(ctx, c.timeout.ListOrders, c.timeWait.ListOrders, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.ListOrders(grpcCtx, c.mapper.ToListOrdersRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToListOrdersResult(resp), nil
}

func (c *client) UpdateOrderStatus(ctx context.Context, input *UpdateOrderStatusInput) (*UpdateOrderStatusResult, error) {
	var resp *orderv1.UpdateOrderStatusResponse
	err := c.grpcCall(ctx, c.timeout.UpdateOrderStatus, c.timeWait.UpdateOrderStatus, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.UpdateOrderStatus(grpcCtx, c.mapper.ToUpdateOrderStatusRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetOrder() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToUpdateOrderStatusResult(resp), nil
}

func (c *client) SoftDeleteOrder(ctx context.Context, input *SoftDeleteOrderInput) (*SoftDeleteOrderResult, error) {
	var resp *orderv1.SoftDeleteOrderResponse
	err := c.grpcCall(ctx, c.timeout.SoftDeleteOrder, c.timeWait.SoftDeleteOrder, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.SoftDeleteOrder(grpcCtx, c.mapper.ToSoftDeleteOrderRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetOrder() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToSoftDeleteOrderResult(resp), nil
}

func (c *client) RestoreOrder(ctx context.Context, input *RestoreOrderInput) (*RestoreOrderResult, error) {
	var resp *orderv1.RestoreOrderResponse
	err := c.grpcCall(ctx, c.timeout.RestoreOrder, c.timeWait.RestoreOrder, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.RestoreOrder(grpcCtx, c.mapper.ToRestoreOrderRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetOrder() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToRestoreOrderResult(resp), nil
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
			c.logger.Info(strings.Join([]string{"Lần gọi order-service thứ ", strconv.Itoa(i + 1), " thất bại, đang thử lại..."}, ""))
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
