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
	GetBulkDiscountTiersForProduct(context.Context, *GetBulkDiscountTiersForProductInput) (*GetBulkDiscountTiersForProductResult, error)
	ListBulkDiscountTiers(context.Context, *ListBulkDiscountTiersInput) (*ListBulkDiscountTiersResult, error)
	CreateBulkDiscountTier(context.Context, *CreateBulkDiscountTierInput) (*CreateBulkDiscountTierResult, error)
	GetBulkDiscountTierById(context.Context, *GetBulkDiscountTierByIdInput) (*GetBulkDiscountTierByIdResult, error)
	UpdateBulkDiscountTier(context.Context, *UpdateBulkDiscountTierInput) (*UpdateBulkDiscountTierResult, error)
	DeleteBulkDiscountTier(context.Context, *DeleteBulkDiscountTierInput) error
}

type ClientDeps struct {
	Cc       grpc.ClientConnInterface
	Mapper   ClientMapper
	Timeout  ClientTimeoutConfig
	TimeWait ClientTimeWaitConfig
	Logger   *logger.Logger
}

type client struct {
	public     productv1.BulkDiscountServiceClient
	management productv1.BulkDiscountManagementServiceClient
	mapper     ClientMapper
	timeout    ClientTimeoutConfig
	timeWait   ClientTimeWaitConfig
	logger     *logger.Logger
}

func NewClient(deps ClientDeps) Client {
	return &client{
		public:     productv1.NewBulkDiscountServiceClient(deps.Cc),
		management: productv1.NewBulkDiscountManagementServiceClient(deps.Cc),
		mapper:     deps.Mapper,
		timeout:    deps.Timeout,
		timeWait:   deps.TimeWait,
		logger:     deps.Logger,
	}
}

func (c *client) GetBulkDiscountTiersForProduct(ctx context.Context, input *GetBulkDiscountTiersForProductInput) (*GetBulkDiscountTiersForProductResult, error) {
	var resp *productv1.GetBulkDiscountTiersForProductResponse

	err := c.grpcCall(ctx, c.timeout.GetBulkDiscountTiersForProduct, c.timeWait.GetBulkDiscountTiersForProduct, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.GetBulkDiscountTiersForProduct(grpcCtx, c.mapper.ToGetBulkDiscountTiersForProductRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, http.New().
			InternalServerError().
			WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").
			AsError()
	}

	return c.mapper.ToGetBulkDiscountTiersForProductResult(resp), nil
}

func (c *client) ListBulkDiscountTiers(ctx context.Context, input *ListBulkDiscountTiersInput) (*ListBulkDiscountTiersResult, error) {
	var resp *productv1.ListBulkDiscountTiersResponse

	err := c.grpcCall(ctx, c.timeout.ListBulkDiscountTiers, c.timeWait.ListBulkDiscountTiers, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.ListBulkDiscountTiers(grpcCtx, c.mapper.ToListBulkDiscountTiersRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, http.New().
			InternalServerError().
			WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").
			AsError()
	}

	return c.mapper.ToListBulkDiscountTiersResult(resp), nil
}

func (c *client) CreateBulkDiscountTier(ctx context.Context, input *CreateBulkDiscountTierInput) (*CreateBulkDiscountTierResult, error) {
	var resp *productv1.CreateBulkDiscountTierResponse

	err := c.grpcCall(ctx, c.timeout.CreateBulkDiscountTier, c.timeWait.CreateBulkDiscountTier, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.CreateBulkDiscountTier(grpcCtx, c.mapper.ToCreateBulkDiscountTierRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, http.New().
			InternalServerError().
			WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").
			AsError()
	}

	return c.mapper.ToCreateBulkDiscountTierResult(resp), nil
}

func (c *client) GetBulkDiscountTierById(ctx context.Context, input *GetBulkDiscountTierByIdInput) (*GetBulkDiscountTierByIdResult, error) {
	var resp *productv1.GetBulkDiscountTierByIdResponse

	err := c.grpcCall(ctx, c.timeout.GetBulkDiscountTierById, c.timeWait.GetBulkDiscountTierById, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.GetBulkDiscountTierById(grpcCtx, c.mapper.ToGetBulkDiscountTierByIdRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, http.New().
			InternalServerError().
			WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").
			AsError()
	}

	return c.mapper.ToGetBulkDiscountTierByIdResult(resp), nil
}

func (c *client) UpdateBulkDiscountTier(ctx context.Context, input *UpdateBulkDiscountTierInput) (*UpdateBulkDiscountTierResult, error) {
	var resp *productv1.UpdateBulkDiscountTierResponse

	err := c.grpcCall(ctx, c.timeout.UpdateBulkDiscountTier, c.timeWait.UpdateBulkDiscountTier, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.UpdateBulkDiscountTier(grpcCtx, c.mapper.ToUpdateBulkDiscountTierRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, http.New().
			InternalServerError().
			WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").
			AsError()
	}

	return c.mapper.ToUpdateBulkDiscountTierResult(resp), nil
}

func (c *client) DeleteBulkDiscountTier(ctx context.Context, input *DeleteBulkDiscountTierInput) error {
	return c.grpcCall(ctx, c.timeout.DeleteBulkDiscountTier, c.timeWait.DeleteBulkDiscountTier, func(grpcCtx context.Context) error {
		_, err := c.management.DeleteBulkDiscountTier(grpcCtx, c.mapper.ToDeleteBulkDiscountTierRequest(input))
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
			c.logger.Info(strings.Join([]string{"Lần gọi bulk-discount-service thứ ", strconv.Itoa(i + 1), " thất bại, đang thử lại..."}, ""))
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
