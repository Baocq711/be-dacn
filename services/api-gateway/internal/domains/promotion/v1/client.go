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
	GetActivePromotions(context.Context, *GetActivePromotionsInput) (*GetActivePromotionsResult, error)
	ValidatePromotion(context.Context, *ValidatePromotionInput) (*ValidatePromotionResult, error)
	ListPromotions(context.Context, *ListPromotionsInput) (*ListPromotionsResult, error)
	CreatePromotion(context.Context, *CreatePromotionInput) (*CreatePromotionResult, error)
	GetPromotionById(context.Context, *GetPromotionByIdInput) (*GetPromotionByIdResult, error)
	UpdatePromotion(context.Context, *UpdatePromotionInput) (*UpdatePromotionResult, error)
	DeletePromotion(context.Context, *DeletePromotionInput) error
	GetPromotionUsageStats(context.Context, *GetPromotionUsageStatsInput) (*GetPromotionUsageStatsResult, error)
}

type ClientDeps struct {
	Cc       grpc.ClientConnInterface
	Mapper   ClientMapper
	Timeout  ClientTimeoutConfig
	TimeWait ClientTimeWaitConfig
	Logger   *logger.Logger
}

type client struct {
	public     productv1.PromotionServiceClient
	management productv1.PromotionManagementServiceClient
	mapper     ClientMapper
	timeout    ClientTimeoutConfig
	timeWait   ClientTimeWaitConfig
	logger     *logger.Logger
}

func NewClient(deps ClientDeps) Client {
	return &client{
		public:     productv1.NewPromotionServiceClient(deps.Cc),
		management: productv1.NewPromotionManagementServiceClient(deps.Cc),
		mapper:     deps.Mapper,
		timeout:    deps.Timeout,
		timeWait:   deps.TimeWait,
		logger:     deps.Logger,
	}
}

func (c *client) GetActivePromotions(ctx context.Context, input *GetActivePromotionsInput) (*GetActivePromotionsResult, error) {
	var resp *productv1.GetActivePromotionsResponse

	err := c.grpcCall(ctx, c.timeout.GetActivePromotions, c.timeWait.GetActivePromotions, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.GetActivePromotions(grpcCtx, c.mapper.ToGetActivePromotionsRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").AsError()
	}

	return c.mapper.ToGetActivePromotionsResult(resp), nil
}

func (c *client) ValidatePromotion(ctx context.Context, input *ValidatePromotionInput) (*ValidatePromotionResult, error) {
	var resp *productv1.ValidatePromotionResponse

	err := c.grpcCall(ctx, c.timeout.ValidatePromotion, c.timeWait.ValidatePromotion, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.ValidatePromotion(grpcCtx, c.mapper.ToValidatePromotionRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").AsError()
	}

	return c.mapper.ToValidatePromotionResult(resp), nil
}

func (c *client) ListPromotions(ctx context.Context, input *ListPromotionsInput) (*ListPromotionsResult, error) {
	var resp *productv1.ListPromotionsResponse

	err := c.grpcCall(ctx, c.timeout.ListPromotions, c.timeWait.ListPromotions, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.ListPromotions(grpcCtx, c.mapper.ToListPromotionsRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").AsError()
	}

	return c.mapper.ToListPromotionsResult(resp), nil
}

func (c *client) CreatePromotion(ctx context.Context, input *CreatePromotionInput) (*CreatePromotionResult, error) {
	var resp *productv1.CreatePromotionResponse

	err := c.grpcCall(ctx, c.timeout.CreatePromotion, c.timeWait.CreatePromotion, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.CreatePromotion(grpcCtx, c.mapper.ToCreatePromotionRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil || resp.Promotion == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: promotion trong response từ gRPC là nil").AsError()
	}

	return c.mapper.ToCreatePromotionResult(resp), nil
}

func (c *client) GetPromotionById(ctx context.Context, input *GetPromotionByIdInput) (*GetPromotionByIdResult, error) {
	var resp *productv1.GetPromotionByIdResponse

	err := c.grpcCall(ctx, c.timeout.GetPromotionById, c.timeWait.GetPromotionById, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.GetPromotionById(grpcCtx, c.mapper.ToGetPromotionByIdRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil || resp.Promotion == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: promotion trong response từ gRPC là nil").AsError()
	}

	return c.mapper.ToGetPromotionByIdResult(resp), nil
}

func (c *client) UpdatePromotion(ctx context.Context, input *UpdatePromotionInput) (*UpdatePromotionResult, error) {
	var resp *productv1.UpdatePromotionResponse

	err := c.grpcCall(ctx, c.timeout.UpdatePromotion, c.timeWait.UpdatePromotion, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.UpdatePromotion(grpcCtx, c.mapper.ToUpdatePromotionRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil || resp.Promotion == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: promotion trong response từ gRPC là nil").AsError()
	}

	return c.mapper.ToUpdatePromotionResult(resp), nil
}

func (c *client) DeletePromotion(ctx context.Context, input *DeletePromotionInput) error {
	return c.grpcCall(ctx, c.timeout.DeletePromotion, c.timeWait.DeletePromotion, func(grpcCtx context.Context) error {
		_, err := c.management.DeletePromotion(grpcCtx, c.mapper.ToDeletePromotionRequest(input))
		return err
	})
}

func (c *client) GetPromotionUsageStats(ctx context.Context, input *GetPromotionUsageStatsInput) (*GetPromotionUsageStatsResult, error) {
	var resp *productv1.GetPromotionUsageStatsResponse

	err := c.grpcCall(ctx, c.timeout.GetPromotionUsageStats, c.timeWait.GetPromotionUsageStats, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.GetPromotionUsageStats(grpcCtx, c.mapper.ToGetPromotionUsageStatsRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").AsError()
	}

	return c.mapper.ToGetPromotionUsageStatsResult(resp), nil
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
			c.logger.Info(strings.Join([]string{"Lần gọi promotion-service thứ ", strconv.Itoa(i + 1), " thất bại, đang thử lại..."}, ""))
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
