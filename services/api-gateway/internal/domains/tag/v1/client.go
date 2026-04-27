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
	ListTags(context.Context, *ListTagsInput) (*ListTagsResult, error)
	CreateTag(context.Context, *CreateTagInput) (*CreateTagResult, error)
	GetTagById(context.Context, *GetTagByIdInput) (*GetTagByIdResult, error)
	GetTagBySlug(context.Context, *GetTagBySlugInput) (*GetTagBySlugResult, error)
	UpdateTag(context.Context, *UpdateTagInput) (*UpdateTagResult, error)
	DeleteTag(context.Context, *DeleteTagInput) error
	ListTagsByProductId(context.Context, *ListTagsByProductIdInput) (*ListTagsByProductIdResult, error)
	AddProductTag(context.Context, *ProductTagInput) error
	RemoveProductTag(context.Context, *ProductTagInput) error
}

type ClientDeps struct {
	Cc       grpc.ClientConnInterface
	Mapper   ClientMapper
	Timeout  ClientTimeoutConfig
	TimeWait ClientTimeWaitConfig
	Logger   *logger.Logger
}

type client struct {
	public     productv1.TagServiceClient
	management productv1.TagManagementServiceClient
	mapper     ClientMapper
	timeout    ClientTimeoutConfig
	timeWait   ClientTimeWaitConfig
	logger     *logger.Logger
}

func NewClient(deps ClientDeps) Client {
	return &client{
		public:     productv1.NewTagServiceClient(deps.Cc),
		management: productv1.NewTagManagementServiceClient(deps.Cc),
		mapper:     deps.Mapper,
		timeout:    deps.Timeout,
		timeWait:   deps.TimeWait,
		logger:     deps.Logger,
	}
}

func (c *client) ListTags(ctx context.Context, input *ListTagsInput) (*ListTagsResult, error) {
	var resp *productv1.ListTagsResponse

	err := c.grpcCall(ctx, c.timeout.ListTags, c.timeWait.ListTags, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.ListTags(grpcCtx, c.mapper.ToListTagsRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").AsError()
	}

	return c.mapper.ToListTagsResult(resp), nil
}

func (c *client) CreateTag(ctx context.Context, input *CreateTagInput) (*CreateTagResult, error) {
	var resp *productv1.CreateTagResponse

	err := c.grpcCall(ctx, c.timeout.CreateTag, c.timeWait.CreateTag, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.CreateTag(grpcCtx, c.mapper.ToCreateTagRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil || resp.Tag == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: tag trong response từ gRPC là nil").AsError()
	}

	return c.mapper.ToCreateTagResult(resp), nil
}

func (c *client) GetTagById(ctx context.Context, input *GetTagByIdInput) (*GetTagByIdResult, error) {
	var resp *productv1.GetTagByIdResponse

	err := c.grpcCall(ctx, c.timeout.GetTagById, c.timeWait.GetTagById, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.GetTagById(grpcCtx, c.mapper.ToGetTagByIdRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil || resp.Tag == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: tag trong response từ gRPC là nil").AsError()
	}

	return c.mapper.ToGetTagByIdResult(resp), nil
}

func (c *client) GetTagBySlug(ctx context.Context, input *GetTagBySlugInput) (*GetTagBySlugResult, error) {
	var resp *productv1.GetTagBySlugResponse

	err := c.grpcCall(ctx, c.timeout.GetTagBySlug, c.timeWait.GetTagBySlug, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.GetTagBySlug(grpcCtx, c.mapper.ToGetTagBySlugRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil || resp.Tag == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: tag trong response từ gRPC là nil").AsError()
	}

	return c.mapper.ToGetTagBySlugResult(resp), nil
}

func (c *client) UpdateTag(ctx context.Context, input *UpdateTagInput) (*UpdateTagResult, error) {
	var resp *productv1.UpdateTagResponse

	err := c.grpcCall(ctx, c.timeout.UpdateTag, c.timeWait.UpdateTag, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.UpdateTag(grpcCtx, c.mapper.ToUpdateTagRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil || resp.Tag == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: tag trong response từ gRPC là nil").AsError()
	}

	return c.mapper.ToUpdateTagResult(resp), nil
}

func (c *client) DeleteTag(ctx context.Context, input *DeleteTagInput) error {
	return c.grpcCall(ctx, c.timeout.DeleteTag, c.timeWait.DeleteTag, func(grpcCtx context.Context) error {
		_, err := c.management.DeleteTag(grpcCtx, c.mapper.ToDeleteTagRequest(input))
		return err
	})
}

func (c *client) ListTagsByProductId(ctx context.Context, input *ListTagsByProductIdInput) (*ListTagsByProductIdResult, error) {
	var resp *productv1.ListTagsByProductIdResponse

	err := c.grpcCall(ctx, c.timeout.ListTagsByProductId, c.timeWait.ListTagsByProductId, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.ListTagsByProductId(grpcCtx, c.mapper.ToListTagsByProductIdRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").AsError()
	}

	return c.mapper.ToListTagsByProductIdResult(resp), nil
}

func (c *client) AddProductTag(ctx context.Context, input *ProductTagInput) error {
	return c.grpcCall(ctx, c.timeout.AddProductTag, c.timeWait.AddProductTag, func(grpcCtx context.Context) error {
		_, err := c.management.AddProductTag(grpcCtx, c.mapper.ToAddProductTagRequest(input))
		return err
	})
}

func (c *client) RemoveProductTag(ctx context.Context, input *ProductTagInput) error {
	return c.grpcCall(ctx, c.timeout.RemoveProductTag, c.timeWait.RemoveProductTag, func(grpcCtx context.Context) error {
		_, err := c.management.RemoveProductTag(grpcCtx, c.mapper.ToRemoveProductTagRequest(input))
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
			c.logger.Info(strings.Join([]string{"Lần gọi tag-service thứ ", strconv.Itoa(i + 1), " thất bại, đang thử lại..."}, ""))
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
