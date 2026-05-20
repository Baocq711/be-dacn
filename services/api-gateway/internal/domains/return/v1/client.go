package v1

import (
	"context"
	"strconv"
	"strings"
	"time"

	commonv1 "github.com/Baocq711/be-dacn/shared/pb/common/v1"
	orderv1 "github.com/Baocq711/be-dacn/shared/pb/order/v1"
	httpErrors "github.com/Baocq711/be-dacn/shared/pkg/errors/http"
	httpDto "github.com/Baocq711/be-dacn/shared/pkg/http/dto"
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
	Timeout  ClientTimeoutConfig
	TimeWait ClientTimeWaitConfig
	Logger   *logger.Logger
}

type client struct {
	public     orderv1.ReturnServiceClient
	management orderv1.ReturnManagementServiceClient
	timeout    ClientTimeoutConfig
	timeWait   ClientTimeWaitConfig
	logger     *logger.Logger
}

func NewClient(deps ClientDeps) Client {
	return &client{
		public:     orderv1.NewReturnServiceClient(deps.Cc),
		management: orderv1.NewReturnManagementServiceClient(deps.Cc),
		timeout:    deps.Timeout,
		timeWait:   deps.TimeWait,
		logger:     deps.Logger,
	}
}

func (c *client) CreateReturnRequest(ctx context.Context, input *CreateReturnRequestInput, _ string) (*CreateReturnRequestResult, error) {
	items := make([]*orderv1.CreateReturnRequestRequest_Item, len(input.Items))
	for i, it := range input.Items {
		items[i] = &orderv1.CreateReturnRequestRequest_Item{
			OrderItemId:   it.OrderItemId,
			Quantity:      it.Quantity,
			ItemCondition: ItemConditionToProto(it.ItemCondition),
		}
	}
	req := &orderv1.CreateReturnRequestRequest{
		OrderId:      input.OrderId,
		ReasonCode:   ReasonCodeToProto(input.ReasonCode),
		ReasonText:   input.ReasonText,
		Photos:       input.Photos,
		RefundMethod: RefundMethodToProto(input.RefundMethod),
		Items:        items,
	}
	var resp *orderv1.CreateReturnRequestResponse
	if err := c.grpcCall(ctx, c.timeout.CreateReturnRequest, c.timeWait.CreateReturnRequest, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.CreateReturnRequest(grpcCtx, req)
		return err
	}); err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, httpErrors.New().InternalServerError().WithLoggerMessage("nil response").AsError()
	}
	out := &CreateReturnRequestResult{
		ReturnRequest: ReturnRequestFromProto(resp.GetReturnRequest()),
		Items:         make([]*ReturnRequestItem, len(resp.GetItems())),
	}
	for i, it := range resp.GetItems() {
		out.Items[i] = ReturnRequestItemFromProto(it)
	}
	return out, nil
}

func (c *client) GetReturnRequestById(ctx context.Context, input *GetReturnRequestByIdInput) (*GetReturnRequestByIdResult, error) {
	var resp *orderv1.GetReturnRequestByIdResponse
	if err := c.grpcCall(ctx, c.timeout.GetReturnRequestById, c.timeWait.GetReturnRequestById, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.GetReturnRequestById(grpcCtx, &orderv1.GetReturnRequestByIdRequest{ReturnRequestId: input.ReturnRequestId})
		return err
	}); err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, httpErrors.New().InternalServerError().WithLoggerMessage("nil response").AsError()
	}
	return buildGetResult(resp), nil
}

func (c *client) ListMyReturnRequests(ctx context.Context, input *ListReturnRequestsInput) (*ListReturnRequestsResult, error) {
	var statusProto *orderv1.ReturnStatus
	if input.Status != nil {
		v := StatusToProto(*input.Status)
		statusProto = &v
	}
	req := &orderv1.ListMyReturnRequestsRequest{
		PaginationRequest: buildProtoPagination(input.PaginationRequest),
		Status:            statusProto,
	}
	var resp *orderv1.ListMyReturnRequestsResponse
	if err := c.grpcCall(ctx, c.timeout.ListMyReturnRequests, c.timeWait.ListMyReturnRequests, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.ListMyReturnRequests(grpcCtx, req)
		return err
	}); err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, httpErrors.New().InternalServerError().WithLoggerMessage("nil response").AsError()
	}
	return buildListResult(resp.GetReturnRequests(), resp.GetPaginationResponse()), nil
}

func (c *client) CancelReturnRequest(ctx context.Context, input *CancelReturnInput) error {
	return c.grpcCall(ctx, c.timeout.CancelReturnRequest, c.timeWait.CancelReturnRequest, func(grpcCtx context.Context) error {
		_, err := c.public.CancelReturnRequest(grpcCtx, &orderv1.CancelReturnRequestRequest{ReturnRequestId: input.ReturnRequestId})
		return err
	})
}

func (c *client) ListReturnRequestsForAdmin(ctx context.Context, input *ListReturnRequestsInput) (*ListReturnRequestsResult, error) {
	var statusProto *orderv1.ReturnStatus
	if input.Status != nil {
		v := StatusToProto(*input.Status)
		statusProto = &v
	}
	req := &orderv1.ListReturnRequestsForAdminRequest{
		PaginationRequest: buildProtoPagination(input.PaginationRequest),
		Status:            statusProto,
	}
	var resp *orderv1.ListReturnRequestsForAdminResponse
	if err := c.grpcCall(ctx, c.timeout.ListReturnRequestsForAdmin, c.timeWait.ListReturnRequestsForAdmin, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.ListReturnRequestsForAdmin(grpcCtx, req)
		return err
	}); err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, httpErrors.New().InternalServerError().WithLoggerMessage("nil response").AsError()
	}
	return buildListResult(resp.GetReturnRequests(), resp.GetPaginationResponse()), nil
}

func (c *client) ApproveReturnRequest(ctx context.Context, input *AdminActionInput) (*GetReturnRequestByIdResult, error) {
	var resp *orderv1.GetReturnRequestByIdResponse
	if err := c.grpcCall(ctx, c.timeout.ApproveReturnRequest, c.timeWait.ApproveReturnRequest, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.ApproveReturnRequest(grpcCtx, &orderv1.ApproveReturnRequestRequest{
			ReturnRequestId: input.ReturnRequestId,
			AdminNote:       input.AdminNote,
		})
		return err
	}); err != nil {
		return nil, err
	}
	return buildGetResult(resp), nil
}

func (c *client) RejectReturnRequest(ctx context.Context, input *AdminActionInput) (*GetReturnRequestByIdResult, error) {
	var resp *orderv1.GetReturnRequestByIdResponse
	if err := c.grpcCall(ctx, c.timeout.RejectReturnRequest, c.timeWait.RejectReturnRequest, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.RejectReturnRequest(grpcCtx, &orderv1.RejectReturnRequestRequest{
			ReturnRequestId: input.ReturnRequestId,
			AdminNote:       input.AdminNote,
		})
		return err
	}); err != nil {
		return nil, err
	}
	return buildGetResult(resp), nil
}

func (c *client) ConfirmReturnReceived(ctx context.Context, input *AdminActionInput) (*GetReturnRequestByIdResult, error) {
	var resp *orderv1.GetReturnRequestByIdResponse
	if err := c.grpcCall(ctx, c.timeout.ConfirmReturnReceived, c.timeWait.ConfirmReturnReceived, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.ConfirmReturnReceived(grpcCtx, &orderv1.ConfirmReturnReceivedRequest{
			ReturnRequestId: input.ReturnRequestId,
			AdminNote:       input.AdminNote,
		})
		return err
	}); err != nil {
		return nil, err
	}
	return buildGetResult(resp), nil
}

func (c *client) ProcessRefund(ctx context.Context, input *AdminActionInput) (*GetReturnRequestByIdResult, error) {
	var resp *orderv1.GetReturnRequestByIdResponse
	if err := c.grpcCall(ctx, c.timeout.ProcessRefund, c.timeWait.ProcessRefund, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.ProcessRefund(grpcCtx, &orderv1.ProcessRefundRequest{
			ReturnRequestId: input.ReturnRequestId,
			AdminNote:       input.AdminNote,
		})
		return err
	}); err != nil {
		return nil, err
	}
	return buildGetResult(resp), nil
}

func buildGetResult(resp *orderv1.GetReturnRequestByIdResponse) *GetReturnRequestByIdResult {
	if resp == nil {
		return nil
	}
	items := make([]*ReturnRequestItem, len(resp.GetItems()))
	for i, it := range resp.GetItems() {
		items[i] = ReturnRequestItemFromProto(it)
	}
	return &GetReturnRequestByIdResult{
		ReturnRequest: ReturnRequestFromProto(resp.GetReturnRequest()),
		Items:         items,
	}
}

func buildListResult(rs []*orderv1.ReturnRequest, pr *commonv1.PaginationResponse) *ListReturnRequestsResult {
	requests := make([]*ReturnRequest, len(rs))
	for i, r := range rs {
		requests[i] = ReturnRequestFromProto(r)
	}
	return &ListReturnRequestsResult{
		ReturnRequests:     requests,
		PaginationResponse: httpDto.ToPaginationResponse(pr),
	}
}

func buildProtoPagination(pr *httpDto.PaginationRequest) *commonv1.PaginationRequest {
	return httpDto.ToPaginationRequest(pr)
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
