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
	"google.golang.org/protobuf/types/known/emptypb"
)

type Client interface {
	GetActiveFlashSales(context.Context, *GetActiveFlashSalesInput) (*GetActiveFlashSalesResult, error)
	ListFlashSales(context.Context, *ListFlashSalesInput) (*ListFlashSalesResult, error)
	CreateFlashSale(context.Context, *CreateFlashSaleInput) (*CreateFlashSaleResult, error)
	GetFlashSaleById(context.Context, *GetFlashSaleByIdInput) (*GetFlashSaleByIdResult, error)
	UpdateFlashSale(context.Context, *UpdateFlashSaleInput) (*UpdateFlashSaleResult, error)
	DeleteFlashSale(context.Context, *DeleteFlashSaleInput) error
}

type ClientDeps struct {
	Cc       grpc.ClientConnInterface
	Mapper   ClientMapper
	Timeout  ClientTimeoutConfig
	TimeWait ClientTimeWaitConfig
	Logger   *logger.Logger
}

type client struct {
	public     productv1.FlashSaleServiceClient
	management productv1.FlashSaleManagementServiceClient
	mapper     ClientMapper
	timeout    ClientTimeoutConfig
	timeWait   ClientTimeWaitConfig
	logger     *logger.Logger
}

func NewClient(deps ClientDeps) Client {
	return &client{
		public:     productv1.NewFlashSaleServiceClient(deps.Cc),
		management: productv1.NewFlashSaleManagementServiceClient(deps.Cc),
		mapper:     deps.Mapper,
		timeout:    deps.Timeout,
		timeWait:   deps.TimeWait,
		logger:     deps.Logger,
	}
}

func (c *client) GetActiveFlashSales(ctx context.Context, input *GetActiveFlashSalesInput) (*GetActiveFlashSalesResult, error) {
	var resp *productv1.GetActiveFlashSalesResponse

	err := c.grpcCall(ctx, c.timeout.GetActiveFlashSales, c.timeWait.GetActiveFlashSales, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.GetActiveFlashSales(grpcCtx, &emptypb.Empty{})
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").AsError()
	}

	return c.mapper.ToGetActiveFlashSalesResult(resp), nil
}

func (c *client) ListFlashSales(ctx context.Context, input *ListFlashSalesInput) (*ListFlashSalesResult, error) {
	var resp *productv1.ListFlashSalesResponse

	err := c.grpcCall(ctx, c.timeout.ListFlashSales, c.timeWait.ListFlashSales, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.ListFlashSales(grpcCtx, c.mapper.ToListFlashSalesRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").AsError()
	}

	return c.mapper.ToListFlashSalesResult(resp), nil
}

func (c *client) CreateFlashSale(ctx context.Context, input *CreateFlashSaleInput) (*CreateFlashSaleResult, error) {
	var resp *productv1.CreateFlashSaleResponse

	err := c.grpcCall(ctx, c.timeout.CreateFlashSale, c.timeWait.CreateFlashSale, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.CreateFlashSale(grpcCtx, c.mapper.ToCreateFlashSaleRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil || resp.FlashSale == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: flash sale trong response từ gRPC là nil").AsError()
	}

	return c.mapper.ToCreateFlashSaleResult(resp), nil
}

func (c *client) GetFlashSaleById(ctx context.Context, input *GetFlashSaleByIdInput) (*GetFlashSaleByIdResult, error) {
	var resp *productv1.GetFlashSaleByIdResponse

	err := c.grpcCall(ctx, c.timeout.GetFlashSaleById, c.timeWait.GetFlashSaleById, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.GetFlashSaleById(grpcCtx, c.mapper.ToGetFlashSaleByIdRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil || resp.FlashSale == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: flash sale trong response từ gRPC là nil").AsError()
	}

	return c.mapper.ToGetFlashSaleByIdResult(resp), nil
}

func (c *client) UpdateFlashSale(ctx context.Context, input *UpdateFlashSaleInput) (*UpdateFlashSaleResult, error) {
	var resp *productv1.UpdateFlashSaleResponse

	err := c.grpcCall(ctx, c.timeout.UpdateFlashSale, c.timeWait.UpdateFlashSale, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.UpdateFlashSale(grpcCtx, c.mapper.ToUpdateFlashSaleRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil /*|| resp.FlashSaleId == nil*/ {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: flash sale trong response từ gRPC là nil").AsError()
	}

	return c.mapper.ToUpdateFlashSaleResult(resp), nil
}

func (c *client) DeleteFlashSale(ctx context.Context, input *DeleteFlashSaleInput) error {
	return c.grpcCall(ctx, c.timeout.DeleteFlashSale, c.timeWait.DeleteFlashSale, func(grpcCtx context.Context) error {
		_, err := c.management.DeleteFlashSale(grpcCtx, c.mapper.ToDeleteFlashSaleRequest(input))
		return err
	})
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
			c.logger.Info(strings.Join([]string{"Lần gọi flash-sale-service thứ ", strconv.Itoa(i + 1), " thất bại, đang thử lại..."}, ""))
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
