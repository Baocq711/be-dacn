package v1

import (
	"context"
	"strconv"
	"strings"
	"time"

	orderv1 "github.com/Baocq711/be-dacn/shared/pb/order/v1"
	httpErrors "github.com/Baocq711/be-dacn/shared/pkg/errors/http"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/utils/converter"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Client interface {
	CreateReturnRequest(ctx context.Context, input *CreateReturnRequestInput, userId string) (*CreateReturnRequestResult, error)
	GetReturnRequestById(ctx context.Context, input *GetReturnRequestByIdInput) (*GetReturnRequestByIdResult, error)
	ListMyReturnRequests(ctx context.Context, input *ListReturnRequestsInput) (*ListReturnRequestsResult, error)
	CancelReturnRequest(ctx context.Context, input *CancelReturnInput) error
	ListReturnRequestsForAdmin(ctx context.Context, input *ListReturnRequestsInput) (*ListReturnRequestsResult, error)
	ApproveReturnRequest(ctx context.Context, input *AdminActionInput) (*GetReturnRequestByIdResult, error)
	RejectReturnRequest(ctx context.Context, input *AdminActionInput) (*GetReturnRequestByIdResult, error)
	ConfirmReturnReceived(ctx context.Context, input *AdminActionInput) (*GetReturnRequestByIdResult, error)
	ProcessRefund(ctx context.Context, input *AdminActionInput) (*GetReturnRequestByIdResult, error)
}

type ClientDeps struct {
	Cc       grpc.ClientConnInterface
	Mapper   ClientMapper
	Timeout  ClientTimeoutConfig
	TimeWait ClientTimeWaitConfig
	Logger   *logger.Logger
}

type client struct {
	public     orderv1.ReturnServiceClient
	management orderv1.ReturnManagementServiceClient
	mapper     ClientMapper
	timeout    ClientTimeoutConfig
	timeWait   ClientTimeWaitConfig
	logger     *logger.Logger
}

func NewClient(deps ClientDeps) Client {
	return &client{
		public:     orderv1.NewReturnServiceClient(deps.Cc),
		management: orderv1.NewReturnManagementServiceClient(deps.Cc),
		mapper:     deps.Mapper,
		timeout:    deps.Timeout,
		timeWait:   deps.TimeWait,
		logger:     deps.Logger,
	}
}

func (c *client) CreateReturnRequest(ctx context.Context, input *CreateReturnRequestInput, _ string) (*CreateReturnRequestResult, error) {
	var resp *orderv1.CreateReturnRequestResponse
	if err := c.grpcCall(ctx, c.timeout.CreateReturnRequest, c.timeWait.CreateReturnRequest, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.CreateReturnRequest(grpcCtx, c.mapper.ToCreateReturnRequestProto(input))
		return err
	}); err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToCreateReturnRequestResult(resp), nil
}

func (c *client) GetReturnRequestById(ctx context.Context, input *GetReturnRequestByIdInput) (*GetReturnRequestByIdResult, error) {
	var resp *orderv1.GetReturnRequestByIdResponse
	if err := c.grpcCall(ctx, c.timeout.GetReturnRequestById, c.timeWait.GetReturnRequestById, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.GetReturnRequestById(grpcCtx, c.mapper.ToGetReturnRequestByIdProto(input))
		return err
	}); err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToGetReturnRequestByIdResult(resp), nil
}

func (c *client) ListMyReturnRequests(ctx context.Context, input *ListReturnRequestsInput) (*ListReturnRequestsResult, error) {
	var resp *orderv1.ListMyReturnRequestsResponse
	if err := c.grpcCall(ctx, c.timeout.ListMyReturnRequests, c.timeWait.ListMyReturnRequests, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.ListMyReturnRequests(grpcCtx, c.mapper.ToListMyReturnRequestsProto(input))
		return err
	}); err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToListReturnRequestsResultFromMy(resp), nil
}

func (c *client) CancelReturnRequest(ctx context.Context, input *CancelReturnInput) error {
	return c.grpcCall(ctx, c.timeout.CancelReturnRequest, c.timeWait.CancelReturnRequest, func(grpcCtx context.Context) error {
		_, err := c.public.CancelReturnRequest(grpcCtx, c.mapper.ToCancelReturnRequestProto(input))
		return err
	})
}

func (c *client) ListReturnRequestsForAdmin(ctx context.Context, input *ListReturnRequestsInput) (*ListReturnRequestsResult, error) {
	var resp *orderv1.ListReturnRequestsForAdminResponse
	if err := c.grpcCall(ctx, c.timeout.ListReturnRequestsForAdmin, c.timeWait.ListReturnRequestsForAdmin, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.ListReturnRequestsForAdmin(grpcCtx, c.mapper.ToListReturnRequestsForAdminProto(input))
		return err
	}); err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToListReturnRequestsResultFromAdmin(resp), nil
}

func (c *client) ApproveReturnRequest(ctx context.Context, input *AdminActionInput) (*GetReturnRequestByIdResult, error) {
	var resp *orderv1.GetReturnRequestByIdResponse
	if err := c.grpcCall(ctx, c.timeout.ApproveReturnRequest, c.timeWait.ApproveReturnRequest, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.ApproveReturnRequest(grpcCtx, c.mapper.ToApproveReturnRequestProto(input))
		return err
	}); err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToGetReturnRequestByIdResult(resp), nil
}

func (c *client) RejectReturnRequest(ctx context.Context, input *AdminActionInput) (*GetReturnRequestByIdResult, error) {
	var resp *orderv1.GetReturnRequestByIdResponse
	if err := c.grpcCall(ctx, c.timeout.RejectReturnRequest, c.timeWait.RejectReturnRequest, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.RejectReturnRequest(grpcCtx, c.mapper.ToRejectReturnRequestProto(input))
		return err
	}); err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToGetReturnRequestByIdResult(resp), nil
}

func (c *client) ConfirmReturnReceived(ctx context.Context, input *AdminActionInput) (*GetReturnRequestByIdResult, error) {
	var resp *orderv1.GetReturnRequestByIdResponse
	if err := c.grpcCall(ctx, c.timeout.ConfirmReturnReceived, c.timeWait.ConfirmReturnReceived, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.ConfirmReturnReceived(grpcCtx, c.mapper.ToConfirmReturnReceivedProto(input))
		return err
	}); err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToGetReturnRequestByIdResult(resp), nil
}

func (c *client) ProcessRefund(ctx context.Context, input *AdminActionInput) (*GetReturnRequestByIdResult, error) {
	var resp *orderv1.GetReturnRequestByIdResponse
	if err := c.grpcCall(ctx, c.timeout.ProcessRefund, c.timeWait.ProcessRefund, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.ProcessRefund(grpcCtx, c.mapper.ToProcessRefundProto(input))
		return err
	}); err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToGetReturnRequestByIdResult(resp), nil
}

func (c *client) nilResponseError() error {
	return httpErrors.New().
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
			c.logger.Info(strings.Join([]string{"Lần gọi return-service thứ ", strconv.Itoa(i + 1), " thất bại, đang thử lại..."}, ""))
		}
		time.Sleep(timeWait)
	}
	code, msg, errDetail := converter.GRPCErrorToHTTP(err)
	httpErr := httpErrors.New().WithStatusCode(code).WithMessage(msg).WithErrorDetail(httpErrors.ErrorDetail{Field: errDetail})
	if code >= 500 {
		httpErr = httpErr.AsError()
	}
	return httpErr
}
