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
	UploadImages(context.Context, *UploadImagesInput) (*UploadImagesResult, error)
	DeleteImages(context.Context, *DeleteImagesInput) error
}

type ClientDeps struct {
	Cc       grpc.ClientConnInterface
	Mapper   ClientMapper
	Timeout  ClientTimeoutConfig
	TimeWait ClientTimeWaitConfig
	Logger   *logger.Logger
}

type client struct {
	image    productv1.ImageServiceClient
	mapper   ClientMapper
	timeout  ClientTimeoutConfig
	timeWait ClientTimeWaitConfig
	logger   *logger.Logger
}

func NewClient(deps ClientDeps) Client {
	return &client{
		image:    productv1.NewImageServiceClient(deps.Cc),
		mapper:   deps.Mapper,
		timeout:  deps.Timeout,
		timeWait: deps.TimeWait,
		logger:   deps.Logger,
	}
}

func (c *client) UploadImages(ctx context.Context, input *UploadImagesInput) (*UploadImagesResult, error) {
	var resp *productv1.UploadImagesResponse

	err := c.grpcCall(ctx, c.timeout.UploadImages, c.timeWait.UploadImages, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.image.UploadImages(grpcCtx, c.mapper.ToUploadImagesRequest(input))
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

	return c.mapper.ToUploadImagesResult(resp), nil
}

func (c *client) DeleteImages(ctx context.Context, input *DeleteImagesInput) error {
	return c.grpcCall(ctx, c.timeout.DeleteImages, c.timeWait.DeleteImages, func(grpcCtx context.Context) error {
		_, err := c.image.DeleteImages(grpcCtx, c.mapper.ToDeleteImagesRequest(input))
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
			c.logger.Info(strings.Join([]string{"Lần gọi image-service thứ ", strconv.Itoa(i + 1), " thất bại, đang thử lại..."}, ""))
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
