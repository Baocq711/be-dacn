package v1

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/dto"
	"github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/vnpay"
	"github.com/google/uuid"
)

const (
	defaultPage  int64 = 1
	defaultLimit int64 = 10
)

type ServiceDeps struct {
	Repository             Repository
	Grpc                   *grpc.Error
	VnpayClient            *vnpay.Client
	VnpayFrontendReturnUrl string
}

type Service interface {
	GetPayment(context.Context, *dto.GetPaymentInput) (*dto.GetPaymentResponse, error)
	GetPaymentByOrderId(context.Context, *dto.GetPaymentByOrderIdInput) (*dto.GetPaymentByOrderIdResponse, error)
	ListPayments(context.Context, *dto.ListPaymentsInput) (*dto.ListPaymentsResponse, error)
	UpdatePaymentMethod(context.Context, *dto.UpdatePaymentMethodInput) (*dto.UpdatePaymentMethodResponse, error)
	UpdatePaymentStatus(context.Context, *dto.UpdatePaymentStatusInput) (*dto.UpdatePaymentStatusResponse, error)
	RetryPayment(context.Context, *dto.RetryPaymentInput) (*dto.RetryPaymentResponse, error)
	SoftDeletePayment(context.Context, *dto.SoftDeletePaymentInput) (*dto.SoftDeletePaymentResponse, error)
	RestorePayment(context.Context, *dto.RestorePaymentInput) (*dto.RestorePaymentResponse, error)
	CreatePaymentUrl(context.Context, *dto.CreatePaymentUrlInput) (*dto.CreatePaymentUrlResponse, error)
	HandleVnpayIpn(context.Context, *dto.VnpayIpnInput) (*dto.VnpayIpnResponse, error)
	HandleVnpayReturn(context.Context, *dto.VnpayReturnInput) (*dto.VnpayReturnResponse, error)
	RefundPayment(context.Context, *dto.RefundPaymentInput) (*dto.RefundPaymentResponse, error)
}

type service struct {
	repository             Repository
	grpc                   *grpc.Error
	vnpayClient            *vnpay.Client
	vnpayFrontendReturnUrl string
}

func NewService(deps ServiceDeps) Service {
	return &service{
		repository:             deps.Repository,
		grpc:                   deps.Grpc,
		vnpayClient:            deps.VnpayClient,
		vnpayFrontendReturnUrl: deps.VnpayFrontendReturnUrl,
	}
}

func (s *service) GetPayment(ctx context.Context, input *dto.GetPaymentInput) (*dto.GetPaymentResponse, error) {
	if input.PaymentId == uuid.Nil {
		return nil, s.grpc.InvalidArgument("PaymentId không hợp lệ")
	}

	payment, err := s.repository.GetPaymentById(ctx, &dto.GetPaymentByIdParams{
		PaymentId:      input.PaymentId,
		IncludeDeleted: boolValue(input.IncludeDeleted),
	})
	if err != nil {
		return nil, s.mapPaymentError(err)
	}

	return &dto.GetPaymentResponse{Payment: payment}, nil
}

func (s *service) GetPaymentByOrderId(ctx context.Context, input *dto.GetPaymentByOrderIdInput) (*dto.GetPaymentByOrderIdResponse, error) {
	if input.OrderId == uuid.Nil {
		return nil, s.grpc.InvalidArgument("OrderId không hợp lệ")
	}

	payment, err := s.repository.GetPaymentByOrderId(ctx, &dto.GetPaymentByOrderIdParams{
		OrderId:        input.OrderId,
		IncludeDeleted: boolValue(input.IncludeDeleted),
	})
	if err != nil {
		return nil, s.mapPaymentError(err)
	}

	return &dto.GetPaymentByOrderIdResponse{Payment: payment}, nil
}

func (s *service) ListPayments(ctx context.Context, input *dto.ListPaymentsInput) (*dto.ListPaymentsResponse, error) {
	page, limit, offset, order := resolvePagination(input.PaginationRequest)
	orderBy := stringValue(input.OrderBy, "created_at")
	includeDeleted := boolValue(input.IncludeDeleted)

	params := &dto.ListPaymentsParams{
		IncludeDeleted: includeDeleted,
		OrderId:        input.OrderId,
		Status:         input.Status,
		PaymentMethod:  input.PaymentMethod,
		OrderBy:        orderBy,
		Order:          order,
		Offset:         offset,
		Limit:          limit,
	}

	payments, err := s.repository.ListPayments(ctx, params)
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh sách thanh toán")
	}

	total, err := s.repository.CountPayments(ctx, &dto.CountPaymentsParams{
		IncludeDeleted: includeDeleted,
		OrderId:        input.OrderId,
		Status:         input.Status,
		PaymentMethod:  input.PaymentMethod,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi đếm thanh toán")
	}

	return &dto.ListPaymentsResponse{
		Payments:           payments,
		PaginationResponse: pagination(page, limit, total),
	}, nil
}

func (s *service) UpdatePaymentMethod(ctx context.Context, input *dto.UpdatePaymentMethodInput) (*dto.UpdatePaymentMethodResponse, error) {
	if input.OrderId == uuid.Nil {
		return nil, s.grpc.InvalidArgument("OrderId không hợp lệ")
	}
	if input.PaymentMethod == enum.PaymentMethodUNSPECIFIED {
		return nil, s.grpc.InvalidArgument("Phương thức thanh toán không hợp lệ")
	}

	payment, err := s.repository.UpdatePaymentMethodByOrderId(ctx, &dto.UpdatePaymentMethodByOrderIdParams{
		OrderId:       input.OrderId,
		PaymentMethod: input.PaymentMethod,
	})
	if err != nil {
		return nil, s.mapPaymentError(err)
	}

	return &dto.UpdatePaymentMethodResponse{Payment: payment}, nil
}

func (s *service) UpdatePaymentStatus(ctx context.Context, input *dto.UpdatePaymentStatusInput) (*dto.UpdatePaymentStatusResponse, error) {
	if input.PaymentId == uuid.Nil {
		return nil, s.grpc.InvalidArgument("PaymentId không hợp lệ")
	}
	if input.Status == enum.PaymentStatusUNSPECIFIED {
		return nil, s.grpc.InvalidArgument("Trạng thái thanh toán không hợp lệ")
	}

	payment, err := s.repository.UpdatePaymentStatusById(ctx, &dto.UpdatePaymentStatusByIdParams{
		PaymentId: input.PaymentId,
		Status:    input.Status,
	})
	if err != nil {
		return nil, s.mapPaymentError(err)
	}

	return &dto.UpdatePaymentStatusResponse{Payment: payment}, nil
}

func (s *service) RetryPayment(ctx context.Context, input *dto.RetryPaymentInput) (*dto.RetryPaymentResponse, error) {
	if input.OrderId == uuid.Nil {
		return nil, s.grpc.InvalidArgument("OrderId không hợp lệ")
	}

	if input.PaymentMethod != nil {
		if *input.PaymentMethod == enum.PaymentMethodUNSPECIFIED {
			return nil, s.grpc.InvalidArgument("Phương thức thanh toán không hợp lệ")
		}

		payment, err := s.repository.UpdatePaymentMethodByOrderId(ctx, &dto.UpdatePaymentMethodByOrderIdParams{
			OrderId:       input.OrderId,
			PaymentMethod: *input.PaymentMethod,
		})
		if err != nil {
			return nil, s.mapPaymentError(err)
		}
		return &dto.RetryPaymentResponse{Payment: payment}, nil
	}

	payment, err := s.repository.GetPaymentByOrderId(ctx, &dto.GetPaymentByOrderIdParams{OrderId: input.OrderId})
	if err != nil {
		return nil, s.mapPaymentError(err)
	}

	if payment.Status == enum.PaymentStatusPAID || payment.Status == enum.PaymentStatusREFUNDED {
		return nil, s.grpc.FailedPrecondition("Không thể thanh toán lại giao dịch đã hoàn tất hoặc đã hoàn tiền")
	}

	if payment.Status != enum.PaymentStatusPENDING {
		payment, err = s.repository.UpdatePaymentStatusById(ctx, &dto.UpdatePaymentStatusByIdParams{
			PaymentId: payment.PaymentId,
			Status:    enum.PaymentStatusPENDING,
		})
		if err != nil {
			return nil, s.mapPaymentError(err)
		}
	}

	return &dto.RetryPaymentResponse{Payment: payment}, nil
}

func (s *service) SoftDeletePayment(ctx context.Context, input *dto.SoftDeletePaymentInput) (*dto.SoftDeletePaymentResponse, error) {
	if input.PaymentId == uuid.Nil {
		return nil, s.grpc.InvalidArgument("PaymentId không hợp lệ")
	}

	payment, err := s.repository.SoftDeletePaymentById(ctx, &dto.SoftDeletePaymentByIdParams{PaymentId: input.PaymentId})
	if err != nil {
		return nil, s.mapPaymentError(err)
	}

	return &dto.SoftDeletePaymentResponse{Payment: payment}, nil
}

func (s *service) RestorePayment(ctx context.Context, input *dto.RestorePaymentInput) (*dto.RestorePaymentResponse, error) {
	if input.PaymentId == uuid.Nil {
		return nil, s.grpc.InvalidArgument("PaymentId không hợp lệ")
	}

	payment, err := s.repository.RestorePaymentById(ctx, &dto.RestorePaymentByIdParams{PaymentId: input.PaymentId})
	if err != nil {
		return nil, s.mapPaymentError(err)
	}

	return &dto.RestorePaymentResponse{Payment: payment}, nil
}

func (s *service) CreatePaymentUrl(ctx context.Context, input *dto.CreatePaymentUrlInput) (*dto.CreatePaymentUrlResponse, error) {
	if s.vnpayClient == nil {
		return nil, s.grpc.Unimplemented("Chưa cấu hình Vnpay client")
	}
	if input.OrderId == uuid.Nil {
		return nil, s.grpc.InvalidArgument("OrderId không hợp lệ")
	}

	payment, err := s.repository.GetPaymentByOrderId(ctx, &dto.GetPaymentByOrderIdParams{OrderId: input.OrderId})
	if err != nil {
		return nil, s.mapPaymentError(err)
	}

	if payment.PaymentMethod != enum.PaymentMethodVNPAY {
		return nil, s.grpc.FailedPrecondition("Phương thức thanh toán không phải Vnpay")
	}
	if payment.Status != enum.PaymentStatusPENDING {
		return nil, s.grpc.FailedPrecondition("Thanh toán không ở trạng thái chờ xử lý")
	}

	txnRef, err := uuid.NewV7()
	if err != nil {
		return nil, s.grpc.Internal("Không thể tạo transaction reference")
	}

	locale := input.Locale
	if locale == "" {
		locale = "vn"
	}

	paymentUrl := s.vnpayClient.CreatePaymentUrl(vnpay.CreatePaymentUrlParams{
		Amount:    payment.Amount,
		OrderID:   payment.OrderId.String(),
		TxnRef:    txnRef.String(),
		IPAddr:    input.IpAddress,
		Locale:    locale,
		OrderInfo: fmt.Sprintf("Thanh toan don hang %s", payment.OrderId.String()),
	})

	expiresAt := time.Now().Add(15 * time.Minute)
	_, err = s.repository.SetPaymentTxnRefAndExpiry(ctx, &dto.SetPaymentTxnRefAndExpiryParams{
		OrderId:      input.OrderId,
		TxnRef:       txnRef.String(),
		UrlExpiresAt: expiresAt,
	})
	if err != nil {
		return nil, s.mapPaymentError(err)
	}

	return &dto.CreatePaymentUrlResponse{PaymentUrl: paymentUrl}, nil
}

func (s *service) HandleVnpayIpn(ctx context.Context, input *dto.VnpayIpnInput) (*dto.VnpayIpnResponse, error) {
	if s.vnpayClient == nil {
		return &dto.VnpayIpnResponse{RspCode: vnpay.IpnUnknownError, Message: "Vnpay client not configured"}, nil
	}

	if !s.vnpayClient.VerifySignature(input.Params) {
		return &dto.VnpayIpnResponse{RspCode: vnpay.IpnInvalidHash, Message: "Invalid signature"}, nil
	}

	txnRef := input.Params["vnp_TxnRef"]
	payment, err := s.repository.GetPaymentByTxnRef(ctx, &dto.GetPaymentByTxnRefParams{TxnRef: txnRef})
	if err != nil {
		if errors.Is(err, ErrPaymentNotFound) {
			return &dto.VnpayIpnResponse{RspCode: vnpay.IpnOrderNotFound, Message: "Order not found"}, nil
		}
		return &dto.VnpayIpnResponse{RspCode: vnpay.IpnUnknownError, Message: "Internal error"}, nil
	}

	// Validate amount: vnp_Amount is already * 100
	vnpAmountStr := input.Params["vnp_Amount"]
	vnpAmount, parseErr := strconv.ParseInt(vnpAmountStr, 10, 64)
	if parseErr != nil || vnpAmount/100 != payment.Amount {
		return &dto.VnpayIpnResponse{RspCode: vnpay.IpnInvalidAmount, Message: "Invalid amount"}, nil
	}

	// Idempotency: already processed
	if payment.Status == enum.PaymentStatusPAID || payment.Status == enum.PaymentStatusREFUNDED {
		return &dto.VnpayIpnResponse{RspCode: vnpay.IpnAlreadyUpdated, Message: "Order already updated"}, nil
	}

	respCode := input.Params["vnp_ResponseCode"]
	txnStatus := input.Params["vnp_TransactionStatus"]

	if respCode == vnpay.ResponseCodeSuccess && txnStatus == vnpay.ResponseCodeSuccess {
		paidStatus := enum.PaymentStatusPAID
		transactionNo := input.Params["vnp_TransactionNo"]
		bankCode := input.Params["vnp_BankCode"]
		cardType := input.Params["vnp_CardType"]
		payDate := input.Params["vnp_PayDate"]
		_, err = s.repository.UpdatePaymentVnpayFieldsByOrderId(ctx, &dto.UpdatePaymentVnpayFieldsByOrderIdParams{
			OrderId:                payment.OrderId,
			Status:                 &paidStatus,
			TransactionNo:          &transactionNo,
			BankCode:               &bankCode,
			CardType:               &cardType,
			VnpayResponseCode:      &respCode,
			VnpayPayDate:           &payDate,
			VnpayTransactionStatus: &txnStatus,
		})
	} else {
		failedStatus := enum.PaymentStatusFAILED
		_, err = s.repository.UpdatePaymentStatusById(ctx, &dto.UpdatePaymentStatusByIdParams{
			PaymentId: payment.PaymentId,
			Status:    failedStatus,
		})
	}

	if err != nil {
		return &dto.VnpayIpnResponse{RspCode: vnpay.IpnUnknownError, Message: "Internal error"}, nil
	}

	return &dto.VnpayIpnResponse{RspCode: vnpay.IpnSuccess, Message: "Confirm Success"}, nil
}

func (s *service) HandleVnpayReturn(ctx context.Context, input *dto.VnpayReturnInput) (*dto.VnpayReturnResponse, error) {
	if s.vnpayClient == nil {
		return &dto.VnpayReturnResponse{Status: enum.PaymentStatusPENDING.String(), Message: "Vnpay client not configured"}, nil
	}

	if !s.vnpayClient.VerifySignature(input.Params) {
		return &dto.VnpayReturnResponse{Status: enum.PaymentStatusFAILED.String(), Message: "Invalid signature"}, nil
	}

	txnRef := input.Params["vnp_TxnRef"]
	payment, err := s.repository.GetPaymentByTxnRef(ctx, &dto.GetPaymentByTxnRefParams{TxnRef: txnRef})
	if err != nil {
		if errors.Is(err, ErrPaymentNotFound) {
			return &dto.VnpayReturnResponse{Status: enum.PaymentStatusFAILED.String(), Message: "Order not found"}, nil
		}
		return &dto.VnpayReturnResponse{Status: enum.PaymentStatusFAILED.String(), Message: "Internal error"}, nil
	}

	return &dto.VnpayReturnResponse{
		Status:  payment.Status.String(),
		OrderId: payment.OrderId,
		Amount:  payment.Amount,
		Message: "Vnpay return received",
	}, nil
}

func (s *service) RefundPayment(ctx context.Context, input *dto.RefundPaymentInput) (*dto.RefundPaymentResponse, error) {
	if s.vnpayClient == nil {
		return nil, s.grpc.Unimplemented("Chưa cấu hình Vnpay client")
	}
	if input.OrderId == uuid.Nil {
		return nil, s.grpc.InvalidArgument("OrderId không hợp lệ")
	}

	payment, err := s.repository.GetPaymentByOrderId(ctx, &dto.GetPaymentByOrderIdParams{OrderId: input.OrderId})
	if err != nil {
		return nil, s.mapPaymentError(err)
	}

	if payment.PaymentMethod != enum.PaymentMethodVNPAY {
		return nil, s.grpc.FailedPrecondition("Phương thức thanh toán không phải Vnpay")
	}
	if payment.Status != enum.PaymentStatusPAID {
		return nil, s.grpc.FailedPrecondition("Chỉ có thể hoàn tiền giao dịch đã thanh toán")
	}

	transDate := ""
	if payment.VnpayPayDate != nil {
		transDate = *payment.VnpayPayDate
	}
	transactionNo := ""
	if payment.TransactionNo != nil {
		transactionNo = *payment.TransactionNo
	}
	txnRef := ""
	if payment.TxnRef != nil {
		txnRef = *payment.TxnRef
	}

	refundResp, err := s.vnpayClient.Refund(vnpay.RefundParams{
		TxnRef:        txnRef,
		TransactionNo: transactionNo,
		Amount:        payment.Amount,
		OrderInfo:     fmt.Sprintf("Hoan tien don hang %s: %s", payment.OrderId, input.Reason),
		IPAddr:        input.IpAddress,
		TransDate:     transDate,
	})
	if err != nil {
		return nil, s.grpc.Internal("Lỗi kết nối Vnpay refund")
	}

	if refundResp.ResponseCode != vnpay.ResponseCodeSuccess {
		return nil, s.grpc.FailedPrecondition(fmt.Sprintf("Vnpay refund thất bại: %s", refundResp.Message))
	}

	updated, err := s.repository.UpdatePaymentStatusById(ctx, &dto.UpdatePaymentStatusByIdParams{
		PaymentId: payment.PaymentId,
		Status:    enum.PaymentStatusREFUNDED,
	})
	if err != nil {
		return nil, s.mapPaymentError(err)
	}

	return &dto.RefundPaymentResponse{Payment: updated}, nil
}

func (s *service) mapPaymentError(err error) error {
	if errors.Is(err, ErrPaymentNotFound) {
		return s.grpc.NotFound("Thanh toán không tồn tại")
	}
	return s.grpc.MapDBToGRPC(err, "Lỗi xử lý thanh toán")
}

func resolvePagination(p *grpcDto.PaginationRequest) (page int64, limit int64, offset int64, order string) {
	page = defaultPage
	limit = defaultLimit
	order = "DESC"

	if p != nil {
		if p.Page != nil && *p.Page > 0 {
			page = *p.Page
		}
		if p.Limit != nil && *p.Limit > 0 {
			limit = *p.Limit
		}
		if p.Order != nil {
			order = p.Order.String()
		}
	}

	offset = (page - 1) * limit
	return page, limit, offset, order
}

func pagination(page int64, limit int64, total int64) *grpcDto.PaginationResponse {
	totalPages := int64(0)
	if limit > 0 {
		totalPages = (total + limit - 1) / limit
	}

	return &grpcDto.PaginationResponse{
		CurrentPage: page,
		PageSize:    limit,
		TotalItems:  total,
		TotalPages:  totalPages,
	}
}

func stringValue(value *string, fallback string) string {
	if value == nil || *value == "" {
		return fallback
	}
	return *value
}

func boolValue(value *bool) bool {
	return value != nil && *value
}

func paymentResponseFromCreatePaymentResult(result *dto.CreatePaymentResult) *dto.PaymentResponse {
	if result == nil {
		return nil
	}
	return &dto.PaymentResponse{
		PaymentId:         result.PaymentId,
		OrderId:           result.OrderId,
		PaymentMethod:     result.PaymentMethod,
		Status:            result.Status,
		Amount:            result.Amount,
		PaidAt:            result.PaidAt,
		CreatedAt:         &result.CreatedAt,
		UpdatedAt:         &result.UpdatedAt,
		TransactionNo:     result.TransactionNo,
		BankCode:          result.BankCode,
		CardType:          result.CardType,
		TxnRef:            result.TxnRef,
		VnpayResponseCode: result.VnpayResponseCode,
		DeletedAt:         result.DeletedAt,
	}
}

func paymentResponseFromGetPaymentByIdResult(result *dto.GetPaymentByIdResult) *dto.PaymentResponse {
	if result == nil {
		return nil
	}
	return &dto.PaymentResponse{
		PaymentId:         result.PaymentId,
		OrderId:           result.OrderId,
		PaymentMethod:     result.PaymentMethod,
		Status:            result.Status,
		Amount:            result.Amount,
		PaidAt:            result.PaidAt,
		CreatedAt:         &result.CreatedAt,
		UpdatedAt:         &result.UpdatedAt,
		TransactionNo:     result.TransactionNo,
		BankCode:          result.BankCode,
		CardType:          result.CardType,
		TxnRef:            result.TxnRef,
		VnpayResponseCode: result.VnpayResponseCode,
		DeletedAt:         result.DeletedAt,
	}
}

func paymentResponseFromGetPaymentByOrderIdResult(result *dto.GetPaymentByOrderIdResult) *dto.PaymentResponse {
	if result == nil {
		return nil
	}
	return &dto.PaymentResponse{
		PaymentId:         result.PaymentId,
		OrderId:           result.OrderId,
		PaymentMethod:     result.PaymentMethod,
		Status:            result.Status,
		Amount:            result.Amount,
		PaidAt:            result.PaidAt,
		CreatedAt:         &result.CreatedAt,
		UpdatedAt:         &result.UpdatedAt,
		TransactionNo:     result.TransactionNo,
		BankCode:          result.BankCode,
		CardType:          result.CardType,
		TxnRef:            result.TxnRef,
		VnpayResponseCode: result.VnpayResponseCode,
		VnpayPayDate:      result.VnpayPayDate,
		DeletedAt:         result.DeletedAt,
	}
}

func paymentResponsesFromListPaymentsResults(results []*dto.ListPaymentsResult) []*dto.PaymentResponse {
	payments := make([]*dto.PaymentResponse, 0, len(results))
	for _, result := range results {
		if result == nil {
			continue
		}
		payments = append(payments, &dto.PaymentResponse{
			PaymentId:         result.PaymentId,
			OrderId:           result.OrderId,
			PaymentMethod:     result.PaymentMethod,
			Status:            result.Status,
			Amount:            result.Amount,
			PaidAt:            result.PaidAt,
			CreatedAt:         &result.CreatedAt,
			UpdatedAt:         &result.UpdatedAt,
			TransactionNo:     result.TransactionNo,
			BankCode:          result.BankCode,
			CardType:          result.CardType,
			TxnRef:            result.TxnRef,
			VnpayResponseCode: result.VnpayResponseCode,
			DeletedAt:         result.DeletedAt,
		})
	}
	return payments
}

func paymentResponseFromUpdatePaymentMethodByOrderIdResult(result *dto.UpdatePaymentMethodByOrderIdResult) *dto.PaymentResponse {
	if result == nil {
		return nil
	}
	return &dto.PaymentResponse{
		PaymentId:         result.PaymentId,
		OrderId:           result.OrderId,
		PaymentMethod:     result.PaymentMethod,
		Status:            result.Status,
		Amount:            result.Amount,
		PaidAt:            result.PaidAt,
		CreatedAt:         &result.CreatedAt,
		UpdatedAt:         &result.UpdatedAt,
		TransactionNo:     result.TransactionNo,
		BankCode:          result.BankCode,
		CardType:          result.CardType,
		TxnRef:            result.TxnRef,
		VnpayResponseCode: result.VnpayResponseCode,
		DeletedAt:         result.DeletedAt,
	}
}

func paymentResponseFromUpdatePaymentStatusByIdResult(result *dto.UpdatePaymentStatusByIdResult) *dto.PaymentResponse {
	if result == nil {
		return nil
	}
	return &dto.PaymentResponse{
		PaymentId:         result.PaymentId,
		OrderId:           result.OrderId,
		PaymentMethod:     result.PaymentMethod,
		Status:            result.Status,
		Amount:            result.Amount,
		PaidAt:            result.PaidAt,
		CreatedAt:         &result.CreatedAt,
		UpdatedAt:         &result.UpdatedAt,
		TransactionNo:     result.TransactionNo,
		BankCode:          result.BankCode,
		CardType:          result.CardType,
		TxnRef:            result.TxnRef,
		VnpayResponseCode: result.VnpayResponseCode,
		DeletedAt:         result.DeletedAt,
	}
}

func paymentResponseFromUpdatePaymentVnpayFieldsByOrderIdResult(result *dto.UpdatePaymentVnpayFieldsByOrderIdResult) *dto.PaymentResponse {
	if result == nil {
		return nil
	}
	return &dto.PaymentResponse{
		PaymentId:              result.PaymentId,
		OrderId:                result.OrderId,
		PaymentMethod:          result.PaymentMethod,
		Status:                 result.Status,
		Amount:                 result.Amount,
		PaidAt:                 result.PaidAt,
		CreatedAt:              &result.CreatedAt,
		UpdatedAt:              &result.UpdatedAt,
		TransactionNo:          result.TransactionNo,
		BankCode:               result.BankCode,
		CardType:               result.CardType,
		TxnRef:                 result.TxnRef,
		VnpayResponseCode:      result.VnpayResponseCode,
		VnpayPayDate:           result.VnpayPayDate,
		VnpayTransactionStatus: result.VnpayTransactionStatus,
		DeletedAt:              result.DeletedAt,
	}
}

func paymentResponseFromSoftDeletePaymentByIdResult(result *dto.SoftDeletePaymentByIdResult) *dto.PaymentResponse {
	if result == nil {
		return nil
	}
	return &dto.PaymentResponse{
		PaymentId:         result.PaymentId,
		OrderId:           result.OrderId,
		PaymentMethod:     result.PaymentMethod,
		Status:            result.Status,
		Amount:            result.Amount,
		PaidAt:            result.PaidAt,
		CreatedAt:         &result.CreatedAt,
		UpdatedAt:         &result.UpdatedAt,
		TransactionNo:     result.TransactionNo,
		BankCode:          result.BankCode,
		CardType:          result.CardType,
		TxnRef:            result.TxnRef,
		VnpayResponseCode: result.VnpayResponseCode,
		DeletedAt:         result.DeletedAt,
	}
}

func paymentResponseFromRestorePaymentByIdResult(result *dto.RestorePaymentByIdResult) *dto.PaymentResponse {
	if result == nil {
		return nil
	}
	return &dto.PaymentResponse{
		PaymentId:         result.PaymentId,
		OrderId:           result.OrderId,
		PaymentMethod:     result.PaymentMethod,
		Status:            result.Status,
		Amount:            result.Amount,
		PaidAt:            result.PaidAt,
		CreatedAt:         &result.CreatedAt,
		UpdatedAt:         &result.UpdatedAt,
		TransactionNo:     result.TransactionNo,
		BankCode:          result.BankCode,
		CardType:          result.CardType,
		TxnRef:            result.TxnRef,
		VnpayResponseCode: result.VnpayResponseCode,
		DeletedAt:         result.DeletedAt,
	}
}

func paymentResponseFromGetPaymentByTxnRefResult(result *dto.GetPaymentByTxnRefResult) *dto.PaymentResponse {
	if result == nil {
		return nil
	}
	return &dto.PaymentResponse{
		PaymentId:         result.PaymentId,
		OrderId:           result.OrderId,
		PaymentMethod:     result.PaymentMethod,
		Status:            result.Status,
		Amount:            result.Amount,
		PaidAt:            result.PaidAt,
		CreatedAt:         &result.CreatedAt,
		UpdatedAt:         &result.UpdatedAt,
		TransactionNo:     result.TransactionNo,
		BankCode:          result.BankCode,
		CardType:          result.CardType,
		TxnRef:            result.TxnRef,
		VnpayResponseCode: result.VnpayResponseCode,
		VnpayPayDate:      result.VnpayPayDate,
		DeletedAt:         result.DeletedAt,
	}
}

func paymentResponseFromSetPaymentTxnRefAndExpiryResult(result *dto.SetPaymentTxnRefAndExpiryResult) *dto.PaymentResponse {
	if result == nil {
		return nil
	}
	return &dto.PaymentResponse{
		PaymentId:         result.PaymentId,
		OrderId:           result.OrderId,
		PaymentMethod:     result.PaymentMethod,
		Status:            result.Status,
		Amount:            result.Amount,
		PaidAt:            result.PaidAt,
		CreatedAt:         &result.CreatedAt,
		UpdatedAt:         &result.UpdatedAt,
		TransactionNo:     result.TransactionNo,
		BankCode:          result.BankCode,
		CardType:          result.CardType,
		TxnRef:            result.TxnRef,
		VnpayResponseCode: result.VnpayResponseCode,
		UrlExpiresAt:      result.UrlExpiresAt,
		DeletedAt:         result.DeletedAt,
	}
}
