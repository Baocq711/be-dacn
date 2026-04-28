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
	ListVariantsByProductId(context.Context, *ListVariantsByProductIdInput) (*ListVariantsByProductIdResult, error)
	CreateVariant(context.Context, *CreateVariantInput) (*CreateVariantResult, error)
	GetVariantById(context.Context, *GetVariantByIdInput) (*GetVariantByIdResult, error)
	GetVariantBySku(context.Context, *GetVariantBySkuInput) (*GetVariantBySkuResult, error)
	UpdateVariant(context.Context, *UpdateVariantInput) (*UpdateVariantResult, error)
	DeleteVariant(context.Context, *DeleteVariantInput) error
}

type ClientDeps struct {
	Cc       grpc.ClientConnInterface
	Mapper   ClientMapper
	Timeout  ClientTimeoutConfig
	TimeWait ClientTimeWaitConfig
	Logger   *logger.Logger
}

type client struct {
	public     productv1.VariantServiceClient
	management productv1.VariantManagementServiceClient
	mapper     ClientMapper
	timeout    ClientTimeoutConfig
	timeWait   ClientTimeWaitConfig
	logger     *logger.Logger
}

func NewClient(deps ClientDeps) Client {
	return &client{
		public:     productv1.NewVariantServiceClient(deps.Cc),
		management: productv1.NewVariantManagementServiceClient(deps.Cc),
		mapper:     deps.Mapper,
		timeout:    deps.Timeout,
		timeWait:   deps.TimeWait,
		logger:     deps.Logger,
	}
}

func (c *client) ListVariantsByProductId(ctx context.Context, input *ListVariantsByProductIdInput) (*ListVariantsByProductIdResult, error) {
	var resp *productv1.ListVariantsByProductIdResponse

	err := c.grpcCall(ctx, c.timeout.ListVariantsByProductId, c.timeWait.ListVariantsByProductId, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.ListVariantsByProductId(grpcCtx, c.mapper.ToListVariantsByProductIdRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").AsError()
	}

	return c.mapper.ToListVariantsByProductIdResult(resp), nil
}

func (c *client) CreateVariant(ctx context.Context, input *CreateVariantInput) (*CreateVariantResult, error) {
	var resp *productv1.CreateVariantResponse

	err := c.grpcCall(ctx, c.timeout.CreateVariant, c.timeWait.CreateVariant, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.CreateVariant(grpcCtx, c.mapper.ToCreateVariantRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil || resp.Variant == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: variant trong response từ gRPC là nil").AsError()
	}

	return c.mapper.ToCreateVariantResult(resp), nil
}

func (c *client) GetVariantById(ctx context.Context, input *GetVariantByIdInput) (*GetVariantByIdResult, error) {
	var resp *productv1.GetVariantByIdResponse

	err := c.grpcCall(ctx, c.timeout.GetVariantById, c.timeWait.GetVariantById, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.GetVariantById(grpcCtx, c.mapper.ToGetVariantByIdRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil || resp.Variant == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: variant trong response từ gRPC là nil").AsError()
	}

	return c.mapper.ToGetVariantByIdResult(resp), nil
}

func (c *client) GetVariantBySku(ctx context.Context, input *GetVariantBySkuInput) (*GetVariantBySkuResult, error) {
	var resp *productv1.GetVariantBySkuResponse

	err := c.grpcCall(ctx, c.timeout.GetVariantBySku, c.timeWait.GetVariantBySku, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.GetVariantBySku(grpcCtx, c.mapper.ToGetVariantBySkuRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil || resp.Variant == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: variant trong response từ gRPC là nil").AsError()
	}

	return c.mapper.ToGetVariantBySkuResult(resp), nil
}

func (c *client) UpdateVariant(ctx context.Context, input *UpdateVariantInput) (*UpdateVariantResult, error) {
	var resp *productv1.UpdateVariantResponse

	err := c.grpcCall(ctx, c.timeout.UpdateVariant, c.timeWait.UpdateVariant, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.UpdateVariant(grpcCtx, c.mapper.ToUpdateVariantRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil || resp.Variant == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: variant trong response từ gRPC là nil").AsError()
	}

	return c.mapper.ToUpdateVariantResult(resp), nil
}

func (c *client) DeleteVariant(ctx context.Context, input *DeleteVariantInput) error {
	return c.grpcCall(ctx, c.timeout.DeleteVariant, c.timeWait.DeleteVariant, func(grpcCtx context.Context) error {
		_, err := c.management.DeleteVariant(grpcCtx, c.mapper.ToDeleteVariantRequest(input))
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
			c.logger.Info(strings.Join([]string{"Lần gọi variant-service thứ ", strconv.Itoa(i + 1), " thất bại, đang thử lại..."}, ""))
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
