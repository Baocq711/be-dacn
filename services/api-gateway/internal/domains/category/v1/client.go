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
	ListCategories(context.Context, *ListCategoriesInput) (*ListCategoriesResult, error)
	CreateCategory(context.Context, *CreateCategoryInput) (*CreateCategoryResult, error)
	GetCategoryById(context.Context, *GetCategoryByIdInput) (*GetCategoryByIdResult, error)
	GetCategoryBySlug(context.Context, *GetCategoryBySlugInput) (*GetCategoryBySlugResult, error)
	UpdateCategory(context.Context, *UpdateCategoryInput) (*UpdateCategoryResult, error)
	DeleteCategory(context.Context, *DeleteCategoryInput) error
}

type ClientDeps struct {
	Cc       grpc.ClientConnInterface
	Mapper   ClientMapper
	Timeout  ClientTimeoutConfig
	TimeWait ClientTimeWaitConfig
	Logger   *logger.Logger
}

type client struct {
	public     productv1.CategoryServiceClient
	management productv1.CategoryManagementServiceClient
	mapper     ClientMapper
	timeout    ClientTimeoutConfig
	timeWait   ClientTimeWaitConfig
	logger     *logger.Logger
}

func NewClient(deps ClientDeps) Client {
	return &client{
		public:     productv1.NewCategoryServiceClient(deps.Cc),
		management: productv1.NewCategoryManagementServiceClient(deps.Cc),
		mapper:     deps.Mapper,
		timeout:    deps.Timeout,
		timeWait:   deps.TimeWait,
		logger:     deps.Logger,
	}
}

func (c *client) ListCategories(ctx context.Context, input *ListCategoriesInput) (*ListCategoriesResult, error) {
	var resp *productv1.CategoryServiceListCategoriesResponse

	err := c.grpcCall(ctx, c.timeout.ListCategories, c.timeWait.ListCategories, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.ListCategories(grpcCtx, c.mapper.ToListCategoriesRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").AsError()
	}

	return c.mapper.ToListCategoriesResult(resp), nil
}

func (c *client) CreateCategory(ctx context.Context, input *CreateCategoryInput) (*CreateCategoryResult, error) {
	var resp *productv1.CreateCategoryResponse

	err := c.grpcCall(ctx, c.timeout.CreateCategory, c.timeWait.CreateCategory, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.CreateCategory(grpcCtx, c.mapper.ToCreateCategoryRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil || resp.Category == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: category trong response từ gRPC là nil").AsError()
	}

	return c.mapper.ToCreateCategoryResult(resp), nil
}

func (c *client) GetCategoryById(ctx context.Context, input *GetCategoryByIdInput) (*GetCategoryByIdResult, error) {
	var resp *productv1.CategoryServiceGetCategoryByIdResponse

	err := c.grpcCall(ctx, c.timeout.GetCategoryById, c.timeWait.GetCategoryById, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.GetCategoryById(grpcCtx, c.mapper.ToGetCategoryByIdRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil || resp.Category == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: category trong response từ gRPC là nil").AsError()
	}

	return c.mapper.ToGetCategoryByIdResult(resp), nil
}

func (c *client) GetCategoryBySlug(ctx context.Context, input *GetCategoryBySlugInput) (*GetCategoryBySlugResult, error) {
	var resp *productv1.CategoryServiceGetCategoryBySlugResponse

	err := c.grpcCall(ctx, c.timeout.GetCategoryBySlug, c.timeWait.GetCategoryBySlug, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.GetCategoryBySlug(grpcCtx, c.mapper.ToGetCategoryBySlugRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil || resp.Category == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: category trong response từ gRPC là nil").AsError()
	}

	return c.mapper.ToGetCategoryBySlugResult(resp), nil
}

func (c *client) UpdateCategory(ctx context.Context, input *UpdateCategoryInput) (*UpdateCategoryResult, error) {
	var resp *productv1.UpdateCategoryResponse

	err := c.grpcCall(ctx, c.timeout.UpdateCategory, c.timeWait.UpdateCategory, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.UpdateCategory(grpcCtx, c.mapper.ToUpdateCategoryRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil || resp.Category == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: category trong response từ gRPC là nil").AsError()
	}

	return c.mapper.ToUpdateCategoryResult(resp), nil
}

func (c *client) DeleteCategory(ctx context.Context, input *DeleteCategoryInput) error {
	return c.grpcCall(ctx, c.timeout.DeleteCategory, c.timeWait.DeleteCategory, func(grpcCtx context.Context) error {
		_, err := c.management.DeleteCategory(grpcCtx, c.mapper.ToDeleteCategoryRequest(input))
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
			c.logger.Info(strings.Join([]string{"Lần gọi category-service thứ ", strconv.Itoa(i + 1), " thất bại, đang thử lại..."}, ""))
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
