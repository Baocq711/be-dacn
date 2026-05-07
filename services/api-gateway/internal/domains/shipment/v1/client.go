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
	GetShipment(context.Context, *GetShipmentInput) (*GetShipmentResult, error)
	GetShipmentByOrderId(context.Context, *GetShipmentByOrderIdInput) (*GetShipmentByOrderIdResult, error)
	GetShipmentByOrderIdForManagement(context.Context, *GetShipmentByOrderIdInput) (*GetShipmentByOrderIdResult, error)
	GetShipmentByTrackingNumber(context.Context, *GetShipmentByTrackingNumberInput) (*GetShipmentByTrackingNumberResult, error)
	ListShipments(context.Context, *ListShipmentsInput) (*ListShipmentsResult, error)
	UpdateShipmentStatus(context.Context, *UpdateShipmentStatusInput) (*UpdateShipmentStatusResult, error)
	UpdateTrackingInfo(context.Context, *UpdateTrackingInfoInput) (*UpdateTrackingInfoResult, error)
	SoftDeleteShipment(context.Context, *SoftDeleteShipmentInput) (*SoftDeleteShipmentResult, error)
	RestoreShipment(context.Context, *RestoreShipmentInput) (*RestoreShipmentResult, error)
}

type ClientDeps struct {
	Cc       grpc.ClientConnInterface
	Mapper   ClientMapper
	Timeout  ClientTimeoutConfig
	TimeWait ClientTimeWaitConfig
	Logger   *logger.Logger
}

type client struct {
	public     orderv1.ShipmentServiceClient
	management orderv1.ShipmentManagementServiceClient
	mapper     ClientMapper
	timeout    ClientTimeoutConfig
	timeWait   ClientTimeWaitConfig
	logger     *logger.Logger
}

func NewClient(deps ClientDeps) Client {
	return &client{public: orderv1.NewShipmentServiceClient(deps.Cc), management: orderv1.NewShipmentManagementServiceClient(deps.Cc), mapper: deps.Mapper, timeout: deps.Timeout, timeWait: deps.TimeWait, logger: deps.Logger}
}

func (c *client) GetShipment(ctx context.Context, input *GetShipmentInput) (*GetShipmentResult, error) {
	var resp *orderv1.GetShipmentResponse
	err := c.grpcCall(ctx, c.timeout.GetShipment, c.timeWait.GetShipment, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.GetShipment(grpcCtx, c.mapper.ToGetShipmentRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetShipment() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToGetShipmentResult(resp), nil
}
func (c *client) GetShipmentByOrderId(ctx context.Context, input *GetShipmentByOrderIdInput) (*GetShipmentByOrderIdResult, error) {
	var resp *orderv1.GetShipmentByOrderIdResponse
	err := c.grpcCall(ctx, c.timeout.GetShipmentByOrderId, c.timeWait.GetShipmentByOrderId, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.GetShipmentByOrderId(grpcCtx, c.mapper.ToGetShipmentByOrderIdRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetShipment() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToGetShipmentByOrderIdResult(resp), nil
}

func (c *client) GetShipmentByOrderIdForManagement(ctx context.Context, input *GetShipmentByOrderIdInput) (*GetShipmentByOrderIdResult, error) {
	var resp *orderv1.GetShipmentByOrderIdResponse
	err := c.grpcCall(ctx, c.timeout.GetShipmentByOrderId, c.timeWait.GetShipmentByOrderId, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.GetShipmentByOrderId(grpcCtx, c.mapper.ToGetShipmentByOrderIdRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetShipment() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToGetShipmentByOrderIdResult(resp), nil
}
func (c *client) GetShipmentByTrackingNumber(ctx context.Context, input *GetShipmentByTrackingNumberInput) (*GetShipmentByTrackingNumberResult, error) {
	var resp *orderv1.GetShipmentByTrackingNumberResponse
	err := c.grpcCall(ctx, c.timeout.GetShipmentByTrackingNumber, c.timeWait.GetShipmentByTrackingNumber, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.GetShipmentByTrackingNumber(grpcCtx, c.mapper.ToGetShipmentByTrackingNumberRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetShipment() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToGetShipmentByTrackingNumberResult(resp), nil
}
func (c *client) ListShipments(ctx context.Context, input *ListShipmentsInput) (*ListShipmentsResult, error) {
	var resp *orderv1.ListShipmentsResponse
	err := c.grpcCall(ctx, c.timeout.ListShipments, c.timeWait.ListShipments, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.ListShipments(grpcCtx, c.mapper.ToListShipmentsRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToListShipmentsResult(resp), nil
}
func (c *client) UpdateShipmentStatus(ctx context.Context, input *UpdateShipmentStatusInput) (*UpdateShipmentStatusResult, error) {
	var resp *orderv1.UpdateShipmentStatusResponse
	err := c.grpcCall(ctx, c.timeout.UpdateShipmentStatus, c.timeWait.UpdateShipmentStatus, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.UpdateShipmentStatus(grpcCtx, c.mapper.ToUpdateShipmentStatusRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetShipment() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToUpdateShipmentStatusResult(resp), nil
}
func (c *client) UpdateTrackingInfo(ctx context.Context, input *UpdateTrackingInfoInput) (*UpdateTrackingInfoResult, error) {
	var resp *orderv1.UpdateTrackingInfoResponse
	err := c.grpcCall(ctx, c.timeout.UpdateTrackingInfo, c.timeWait.UpdateTrackingInfo, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.UpdateTrackingInfo(grpcCtx, c.mapper.ToUpdateTrackingInfoRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetShipment() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToUpdateTrackingInfoResult(resp), nil
}
func (c *client) SoftDeleteShipment(ctx context.Context, input *SoftDeleteShipmentInput) (*SoftDeleteShipmentResult, error) {
	var resp *orderv1.SoftDeleteShipmentResponse
	err := c.grpcCall(ctx, c.timeout.SoftDeleteShipment, c.timeWait.SoftDeleteShipment, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.SoftDeleteShipment(grpcCtx, c.mapper.ToSoftDeleteShipmentRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetShipment() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToSoftDeleteShipmentResult(resp), nil
}
func (c *client) RestoreShipment(ctx context.Context, input *RestoreShipmentInput) (*RestoreShipmentResult, error) {
	var resp *orderv1.RestoreShipmentResponse
	err := c.grpcCall(ctx, c.timeout.RestoreShipment, c.timeWait.RestoreShipment, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.RestoreShipment(grpcCtx, c.mapper.ToRestoreShipmentRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetShipment() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToRestoreShipmentResult(resp), nil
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
			c.logger.Info(strings.Join([]string{"Lần gọi shipment-service thứ ", strconv.Itoa(i + 1), " thất bại, đang thử lại..."}, ""))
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
