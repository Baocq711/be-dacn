package v1

import (
	"context"
	"strconv"
	"strings"
	"time"

	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/http"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/utils/converter"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Client interface {
	CheckStock(context.Context, *CheckStockInput) (*CheckStockResult, error)
	GetStockInfo(context.Context, *GetStockInfoInput) (*GetStockInfoResult, error)
	UpdateStock(context.Context, *UpdateStockInput) (*UpdateStockResult, error)
	SetLowStockThreshold(context.Context, *SetLowStockThresholdInput) (*SetLowStockThresholdResult, error)
	SetAllowPreOrder(context.Context, *SetAllowPreOrderInput) (*SetAllowPreOrderResult, error)
	ListLowStockVariants(context.Context, *ListLowStockVariantsInput) (*ListLowStockVariantsResult, error)
	GetStockMovements(context.Context, *GetStockMovementsInput) (*GetStockMovementsResult, error)
	ReserveStock(context.Context, *ReserveStockInput) error
	ReleaseStock(context.Context, *ReleaseStockInput) error
	DeductStock(context.Context, *DeductStockInput) error
	ReturnStock(context.Context, *ReturnStockInput) error
}

type ClientDeps struct {
	Cc       grpc.ClientConnInterface
	Mapper   ClientMapper
	Timeout  ClientTimeoutConfig
	TimeWait ClientTimeWaitConfig
	Logger   *logger.Logger
}

type client struct {
	public     productv1.InventoryServiceClient
	internal   productv1.InventoryInternalServiceClient
	management productv1.InventoryManagementServiceClient
	mapper     ClientMapper
	timeout    ClientTimeoutConfig
	timeWait   ClientTimeWaitConfig
	logger     *logger.Logger
}

func NewClient(deps ClientDeps) Client {
	return &client{
		public:     productv1.NewInventoryServiceClient(deps.Cc),
		internal:   productv1.NewInventoryInternalServiceClient(deps.Cc),
		management: productv1.NewInventoryManagementServiceClient(deps.Cc),
		mapper:     deps.Mapper,
		timeout:    deps.Timeout,
		timeWait:   deps.TimeWait,
		logger:     deps.Logger,
	}
}

func (c *client) CheckStock(ctx context.Context, input *CheckStockInput) (*CheckStockResult, error) {
	var resp *productv1.CheckStockResponse

	err := c.grpcCall(ctx, c.timeout.CheckStock, c.timeWait.CheckStock, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.CheckStock(grpcCtx, c.mapper.ToCheckStockRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToCheckStockResult(resp), nil
}

func (c *client) GetStockInfo(ctx context.Context, input *GetStockInfoInput) (*GetStockInfoResult, error) {
	var resp *productv1.GetStockInfoResponse

	err := c.grpcCall(ctx, c.timeout.GetStockInfo, c.timeWait.GetStockInfo, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.GetStockInfo(grpcCtx, c.mapper.ToGetStockInfoRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.StockInfo == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToGetStockInfoResult(resp), nil
}

func (c *client) UpdateStock(ctx context.Context, input *UpdateStockInput) (*UpdateStockResult, error) {
	var resp *productv1.UpdateStockResponse

	err := c.grpcCall(ctx, c.timeout.UpdateStock, c.timeWait.UpdateStock, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.UpdateStock(grpcCtx, c.mapper.ToUpdateStockRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.StockInfo == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToUpdateStockResult(resp), nil
}

func (c *client) SetLowStockThreshold(ctx context.Context, input *SetLowStockThresholdInput) (*SetLowStockThresholdResult, error) {
	var resp *productv1.SetLowStockThresholdResponse

	err := c.grpcCall(ctx, c.timeout.SetLowStockThreshold, c.timeWait.SetLowStockThreshold, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.SetLowStockThreshold(grpcCtx, c.mapper.ToSetLowStockThresholdRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.StockInfo == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToSetLowStockThresholdResult(resp), nil
}

func (c *client) SetAllowPreOrder(ctx context.Context, input *SetAllowPreOrderInput) (*SetAllowPreOrderResult, error) {
	var resp *productv1.SetAllowPreOrderResponse

	err := c.grpcCall(ctx, c.timeout.SetAllowPreOrder, c.timeWait.SetAllowPreOrder, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.SetAllowPreOrder(grpcCtx, c.mapper.ToSetAllowPreOrderRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.StockInfo == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToSetAllowPreOrderResult(resp), nil
}

func (c *client) ListLowStockVariants(ctx context.Context, input *ListLowStockVariantsInput) (*ListLowStockVariantsResult, error) {
	var resp *productv1.ListLowStockVariantsResponse

	err := c.grpcCall(ctx, c.timeout.ListLowStockVariants, c.timeWait.ListLowStockVariants, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.ListLowStockVariants(grpcCtx, c.mapper.ToListLowStockVariantsRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToListLowStockVariantsResult(resp), nil
}

func (c *client) GetStockMovements(ctx context.Context, input *GetStockMovementsInput) (*GetStockMovementsResult, error) {
	var resp *productv1.GetStockMovementsResponse

	err := c.grpcCall(ctx, c.timeout.GetStockMovements, c.timeWait.GetStockMovements, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.GetStockMovements(grpcCtx, c.mapper.ToGetStockMovementsRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToGetStockMovementsResult(resp), nil
}

func (c *client) ReserveStock(ctx context.Context, input *ReserveStockInput) error {
	return c.grpcCall(ctx, c.timeout.ReserveStock, c.timeWait.ReserveStock, func(grpcCtx context.Context) error {
		_, err := c.internal.ReserveStock(grpcCtx, c.mapper.ToReserveStockRequest(input))
		return err
	})
}

func (c *client) ReleaseStock(ctx context.Context, input *ReleaseStockInput) error {
	return c.grpcCall(ctx, c.timeout.ReleaseStock, c.timeWait.ReleaseStock, func(grpcCtx context.Context) error {
		_, err := c.internal.ReleaseStock(grpcCtx, c.mapper.ToReleaseStockRequest(input))
		return err
	})
}

func (c *client) DeductStock(ctx context.Context, input *DeductStockInput) error {
	return c.grpcCall(ctx, c.timeout.DeductStock, c.timeWait.DeductStock, func(grpcCtx context.Context) error {
		_, err := c.internal.DeductStock(grpcCtx, c.mapper.ToDeductStockRequest(input))
		return err
	})
}

func (c *client) ReturnStock(ctx context.Context, input *ReturnStockInput) error {
	return c.grpcCall(ctx, c.timeout.ReturnStock, c.timeWait.ReturnStock, func(grpcCtx context.Context) error {
		_, err := c.internal.ReturnStock(grpcCtx, c.mapper.ToReturnStockRequest(input))
		return err
	})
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
			c.logger.Info(strings.Join([]string{"Lần gọi inventory-service thứ ", strconv.Itoa(i + 1), " thất bại, đang thử lại..."}, ""))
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
