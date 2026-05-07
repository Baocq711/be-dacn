package v1

import (
	"context"
	"strconv"
	"strings"
	"time"

	orderv1 "github.com/Baocq711/be-dacn/shared/pb/order/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/http"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/utils/converter"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Client interface {
	GetPayment(context.Context, *GetPaymentInput) (*GetPaymentResult, error)
	GetPaymentByOrderId(context.Context, *GetPaymentByOrderIdInput) (*GetPaymentByOrderIdResult, error)
	GetPaymentByOrderIdForManagement(context.Context, *GetPaymentByOrderIdInput) (*GetPaymentByOrderIdResult, error)
	ListPayments(context.Context, *ListPaymentsInput) (*ListPaymentsResult, error)
	UpdatePaymentMethod(context.Context, *UpdatePaymentMethodInput) (*UpdatePaymentMethodResult, error)
	UpdatePaymentStatus(context.Context, *UpdatePaymentStatusInput) (*UpdatePaymentStatusResult, error)
	RetryPayment(context.Context, *RetryPaymentInput) (*RetryPaymentResult, error)
	RetryPaymentForManagement(context.Context, *RetryPaymentInput) (*RetryPaymentResult, error)
	CreatePaymentUrl(context.Context, *CreatePaymentUrlInput) (*CreatePaymentUrlResult, error)
	SoftDeletePayment(context.Context, *SoftDeletePaymentInput) (*SoftDeletePaymentResult, error)
	RestorePayment(context.Context, *RestorePaymentInput) (*RestorePaymentResult, error)
	RefundPayment(context.Context, *RefundPaymentInput) (*RefundPaymentResult, error)
	HandleVnpayIpn(context.Context, *VnpayIpnInput) (*VnpayIpnResult, error)
	HandleVnpayReturn(context.Context, *VnpayReturnInput) (*VnpayReturnResult, error)
}

type ClientDeps struct {
	Cc       grpc.ClientConnInterface
	Mapper   ClientMapper
	Timeout  ClientTimeoutConfig
	TimeWait ClientTimeWaitConfig
	Logger   *logger.Logger
}

type client struct {
	public     orderv1.PaymentServiceClient
	management orderv1.PaymentManagementServiceClient
	internal   orderv1.PaymentInternalServiceClient
	mapper     ClientMapper
	timeout    ClientTimeoutConfig
	timeWait   ClientTimeWaitConfig
	logger     *logger.Logger
}

func NewClient(deps ClientDeps) Client {
	return &client{public: orderv1.NewPaymentServiceClient(deps.Cc), management: orderv1.NewPaymentManagementServiceClient(deps.Cc), internal: orderv1.NewPaymentInternalServiceClient(deps.Cc), mapper: deps.Mapper, timeout: deps.Timeout, timeWait: deps.TimeWait, logger: deps.Logger}
}

func (c *client) GetPayment(ctx context.Context, input *GetPaymentInput) (*GetPaymentResult, error) {
	var resp *orderv1.GetPaymentResponse
	err := c.grpcCall(ctx, c.timeout.GetPayment, c.timeWait.GetPayment, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.GetPayment(grpcCtx, c.mapper.ToGetPaymentRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetPayment() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToGetPaymentResult(resp), nil
}
func (c *client) GetPaymentByOrderId(ctx context.Context, input *GetPaymentByOrderIdInput) (*GetPaymentByOrderIdResult, error) {
	var resp *orderv1.GetPaymentByOrderIdResponse
	err := c.grpcCall(ctx, c.timeout.GetPaymentByOrderId, c.timeWait.GetPaymentByOrderId, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.GetPaymentByOrderId(grpcCtx, c.mapper.ToGetPaymentByOrderIdRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetPayment() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToGetPaymentByOrderIdResult(resp), nil
}

func (c *client) GetPaymentByOrderIdForManagement(ctx context.Context, input *GetPaymentByOrderIdInput) (*GetPaymentByOrderIdResult, error) {
	var resp *orderv1.GetPaymentByOrderIdResponse
	err := c.grpcCall(ctx, c.timeout.GetPaymentByOrderId, c.timeWait.GetPaymentByOrderId, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.GetPaymentByOrderId(grpcCtx, c.mapper.ToGetPaymentByOrderIdRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetPayment() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToGetPaymentByOrderIdResult(resp), nil
}
func (c *client) ListPayments(ctx context.Context, input *ListPaymentsInput) (*ListPaymentsResult, error) {
	var resp *orderv1.ListPaymentsResponse
	err := c.grpcCall(ctx, c.timeout.ListPayments, c.timeWait.ListPayments, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.ListPayments(grpcCtx, c.mapper.ToListPaymentsRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToListPaymentsResult(resp), nil
}
func (c *client) UpdatePaymentMethod(ctx context.Context, input *UpdatePaymentMethodInput) (*UpdatePaymentMethodResult, error) {
	var resp *orderv1.UpdatePaymentMethodResponse
	err := c.grpcCall(ctx, c.timeout.UpdatePaymentMethod, c.timeWait.UpdatePaymentMethod, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.UpdatePaymentMethod(grpcCtx, c.mapper.ToUpdatePaymentMethodRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetPayment() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToUpdatePaymentMethodResult(resp), nil
}
func (c *client) UpdatePaymentStatus(ctx context.Context, input *UpdatePaymentStatusInput) (*UpdatePaymentStatusResult, error) {
	var resp *orderv1.UpdatePaymentStatusResponse
	err := c.grpcCall(ctx, c.timeout.UpdatePaymentStatus, c.timeWait.UpdatePaymentStatus, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.UpdatePaymentStatus(grpcCtx, c.mapper.ToUpdatePaymentStatusRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetPayment() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToUpdatePaymentStatusResult(resp), nil
}
func (c *client) RetryPayment(ctx context.Context, input *RetryPaymentInput) (*RetryPaymentResult, error) {
	var resp *orderv1.RetryPaymentResponse
	err := c.grpcCall(ctx, c.timeout.RetryPayment, c.timeWait.RetryPayment, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.RetryPayment(grpcCtx, c.mapper.ToRetryPaymentRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetPayment() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToRetryPaymentResult(resp), nil
}

func (c *client) RetryPaymentForManagement(ctx context.Context, input *RetryPaymentInput) (*RetryPaymentResult, error) {
	var resp *orderv1.RetryPaymentResponse
	err := c.grpcCall(ctx, c.timeout.RetryPayment, c.timeWait.RetryPayment, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.RetryPayment(grpcCtx, c.mapper.ToRetryPaymentRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetPayment() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToRetryPaymentResult(resp), nil
}
func (c *client) CreatePaymentUrl(ctx context.Context, input *CreatePaymentUrlInput) (*CreatePaymentUrlResult, error) {
	var resp *orderv1.CreatePaymentUrlResponse
	err := c.grpcCall(ctx, c.timeout.CreatePaymentUrl, c.timeWait.CreatePaymentUrl, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.CreatePaymentUrl(grpcCtx, c.mapper.ToCreatePaymentUrlRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToCreatePaymentUrlResult(resp), nil
}
func (c *client) SoftDeletePayment(ctx context.Context, input *SoftDeletePaymentInput) (*SoftDeletePaymentResult, error) {
	var resp *orderv1.SoftDeletePaymentResponse
	err := c.grpcCall(ctx, c.timeout.SoftDeletePayment, c.timeWait.SoftDeletePayment, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.SoftDeletePayment(grpcCtx, c.mapper.ToSoftDeletePaymentRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetPayment() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToSoftDeletePaymentResult(resp), nil
}
func (c *client) RestorePayment(ctx context.Context, input *RestorePaymentInput) (*RestorePaymentResult, error) {
	var resp *orderv1.RestorePaymentResponse
	err := c.grpcCall(ctx, c.timeout.RestorePayment, c.timeWait.RestorePayment, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.RestorePayment(grpcCtx, c.mapper.ToRestorePaymentRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetPayment() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToRestorePaymentResult(resp), nil
}
func (c *client) RefundPayment(ctx context.Context, input *RefundPaymentInput) (*RefundPaymentResult, error) {
	var resp *orderv1.RefundPaymentResponse
	err := c.grpcCall(ctx, c.timeout.RefundPayment, c.timeWait.RefundPayment, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.RefundPayment(grpcCtx, c.mapper.ToRefundPaymentRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetPayment() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToRefundPaymentResult(resp), nil
}
func (c *client) HandleVnpayIpn(ctx context.Context, input *VnpayIpnInput) (*VnpayIpnResult, error) {
	var resp *orderv1.VnpayIpnResponse
	err := c.grpcCall(ctx, c.timeout.HandleVnpayIpn, c.timeWait.HandleVnpayIpn, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.internal.HandleVnpayIpn(grpcCtx, c.mapper.ToHandleVnpayIpnRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToHandleVnpayIpnResult(resp), nil
}
func (c *client) HandleVnpayReturn(ctx context.Context, input *VnpayReturnInput) (*VnpayReturnResult, error) {
	var resp *orderv1.VnpayReturnResponse
	err := c.grpcCall(ctx, c.timeout.HandleVnpayReturn, c.timeWait.HandleVnpayReturn, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.internal.HandleVnpayReturn(grpcCtx, c.mapper.ToHandleVnpayReturnRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToHandleVnpayReturnResult(resp), nil
}

func (c *client) nilResponseError() error {
	return http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").AsError()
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
			c.logger.Info(strings.Join([]string{"Lần gọi payment-service thứ ", strconv.Itoa(i + 1), " thất bại, đang thử lại..."}, ""))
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
