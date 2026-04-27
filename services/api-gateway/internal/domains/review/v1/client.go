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
	CreateReview(context.Context, *CreateReviewInput) (*CreateReviewResult, error)
	GetReviewById(context.Context, *GetReviewByIdInput) (*GetReviewByIdResult, error)
	ListReviewsByProductId(context.Context, *ListReviewsByProductIdInput) (*ListReviewsByProductIdResult, error)
	GetProductRatingStats(context.Context, *GetProductRatingStatsInput) (*GetProductRatingStatsResult, error)
	DeleteMyReview(context.Context, *DeleteReviewInput) error
	ListReviews(context.Context, *ListReviewsInput) (*ListReviewsResult, error)
	ModerateReview(context.Context, *ModerateReviewInput) (*ModerateReviewResult, error)
	DeleteReview(context.Context, *DeleteReviewInput) error
}

type ClientDeps struct {
	Cc       grpc.ClientConnInterface
	Mapper   ClientMapper
	Timeout  ClientTimeoutConfig
	TimeWait ClientTimeWaitConfig
	Logger   *logger.Logger
}

type client struct {
	public     productv1.ReviewServiceClient
	management productv1.ReviewManagementServiceClient
	mapper     ClientMapper
	timeout    ClientTimeoutConfig
	timeWait   ClientTimeWaitConfig
	logger     *logger.Logger
}

func NewClient(deps ClientDeps) Client {
	return &client{
		public:     productv1.NewReviewServiceClient(deps.Cc),
		management: productv1.NewReviewManagementServiceClient(deps.Cc),
		mapper:     deps.Mapper,
		timeout:    deps.Timeout,
		timeWait:   deps.TimeWait,
		logger:     deps.Logger,
	}
}

func (c *client) CreateReview(ctx context.Context, input *CreateReviewInput) (*CreateReviewResult, error) {
	var resp *productv1.CreateReviewResponse

	err := c.grpcCall(ctx, c.timeout.CreateReview, c.timeWait.CreateReview, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.CreateReview(grpcCtx, c.mapper.ToCreateReviewRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil || resp.Review == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: review trong response từ gRPC là nil").AsError()
	}

	return c.mapper.ToCreateReviewResult(resp), nil
}

func (c *client) GetReviewById(ctx context.Context, input *GetReviewByIdInput) (*GetReviewByIdResult, error) {
	var resp *productv1.ReviewServiceGetReviewByIdResponse

	err := c.grpcCall(ctx, c.timeout.GetReviewById, c.timeWait.GetReviewById, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.GetReviewById(grpcCtx, c.mapper.ToGetReviewByIdRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil || resp.Review == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: review trong response từ gRPC là nil").AsError()
	}

	return c.mapper.ToGetReviewByIdResult(resp), nil
}

func (c *client) ListReviewsByProductId(ctx context.Context, input *ListReviewsByProductIdInput) (*ListReviewsByProductIdResult, error) {
	var resp *productv1.ListReviewsByProductIdResponse

	err := c.grpcCall(ctx, c.timeout.ListReviewsByProductId, c.timeWait.ListReviewsByProductId, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.ListReviewsByProductId(grpcCtx, c.mapper.ToListReviewsByProductIdRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").AsError()
	}

	return c.mapper.ToListReviewsByProductIdResult(resp), nil
}

func (c *client) GetProductRatingStats(ctx context.Context, input *GetProductRatingStatsInput) (*GetProductRatingStatsResult, error) {
	var resp *productv1.GetProductRatingStatsResponse

	err := c.grpcCall(ctx, c.timeout.GetProductRatingStats, c.timeWait.GetProductRatingStats, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.GetProductRatingStats(grpcCtx, c.mapper.ToGetProductRatingStatsRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").AsError()
	}

	return c.mapper.ToGetProductRatingStatsResult(resp), nil
}

func (c *client) DeleteMyReview(ctx context.Context, input *DeleteReviewInput) error {
	return c.grpcCall(ctx, c.timeout.DeleteMyReview, c.timeWait.DeleteMyReview, func(grpcCtx context.Context) error {
		_, err := c.public.DeleteMyReview(grpcCtx, c.mapper.ToDeleteReviewRequest(input))
		return err
	})
}

func (c *client) ListReviews(ctx context.Context, input *ListReviewsInput) (*ListReviewsResult, error) {
	var resp *productv1.ListReviewsResponse

	err := c.grpcCall(ctx, c.timeout.ListReviews, c.timeWait.ListReviews, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.ListReviews(grpcCtx, c.mapper.ToListReviewsRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").AsError()
	}

	return c.mapper.ToListReviewsResult(resp), nil
}

func (c *client) ModerateReview(ctx context.Context, input *ModerateReviewInput) (*ModerateReviewResult, error) {
	var resp *productv1.ModerateReviewResponse

	err := c.grpcCall(ctx, c.timeout.ModerateReview, c.timeWait.ModerateReview, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.ModerateReview(grpcCtx, c.mapper.ToModerateReviewRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil || resp.Review == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: review trong response từ gRPC là nil").AsError()
	}

	return c.mapper.ToModerateReviewResult(resp), nil
}

func (c *client) DeleteReview(ctx context.Context, input *DeleteReviewInput) error {
	return c.grpcCall(ctx, c.timeout.DeleteReview, c.timeWait.DeleteReview, func(grpcCtx context.Context) error {
		_, err := c.management.DeleteReview(grpcCtx, c.mapper.ToDeleteReviewRequest(input))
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
			c.logger.Info(strings.Join([]string{"Lần gọi review-service thứ ", strconv.Itoa(i + 1), " thất bại, đang thử lại..."}, ""))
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
