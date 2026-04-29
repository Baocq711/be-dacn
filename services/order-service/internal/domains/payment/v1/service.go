package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/dto"
	"github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

const (
	defaultPage  int64 = 1
	defaultLimit int64 = 10
)

type ServiceDeps struct {
	Repository Repository
	Grpc       *grpc.Error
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
	CreatePaymentURL(context.Context, *dto.CreatePaymentURLInput) (*dto.CreatePaymentURLResponse, error)
	HandleVNPayIPN(context.Context, *dto.VNPayIPNInput) (*dto.VNPayIPNResponse, error)
	HandleVNPayReturn(context.Context, *dto.VNPayReturnInput) (*dto.VNPayReturnResponse, error)
	RefundPayment(context.Context, *dto.RefundPaymentInput) (*dto.RefundPaymentResponse, error)
}

type service struct {
	repository Repository
	grpc       *grpc.Error
}

func NewService(deps ServiceDeps) Service {
	return &service{repository: deps.Repository, grpc: deps.Grpc}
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
	if input.PaymentMethod == enum.PaymentMethod_UNSPECIFIED {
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
	if input.Status == enum.PaymentStatus_UNSPECIFIED {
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
		if *input.PaymentMethod == enum.PaymentMethod_UNSPECIFIED {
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

	if payment.Status == enum.PaymentStatus_PAID || payment.Status == enum.PaymentStatus_REFUNDED {
		return nil, s.grpc.FailedPrecondition("Không thể thanh toán lại giao dịch đã hoàn tất hoặc đã hoàn tiền")
	}

	if payment.Status != enum.PaymentStatus_PENDING {
		paymentId, err := uuid.Parse(payment.PaymentId)
		if err != nil {
			return nil, s.grpc.Internal("PaymentId không hợp lệ trong dữ liệu thanh toán")
		}

		payment, err = s.repository.UpdatePaymentStatusById(ctx, &dto.UpdatePaymentStatusByIdParams{
			PaymentId: paymentId,
			Status:    enum.PaymentStatus_PENDING,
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

func (s *service) CreatePaymentURL(context.Context, *dto.CreatePaymentURLInput) (*dto.CreatePaymentURLResponse, error) {
	return nil, s.grpc.Unimplemented("Chưa cấu hình VNPay client")
}

func (s *service) HandleVNPayIPN(context.Context, *dto.VNPayIPNInput) (*dto.VNPayIPNResponse, error) {
	return &dto.VNPayIPNResponse{RspCode: "00", Message: "Confirm Success"}, nil
}

func (s *service) HandleVNPayReturn(context.Context, *dto.VNPayReturnInput) (*dto.VNPayReturnResponse, error) {
	return &dto.VNPayReturnResponse{Status: enum.PaymentStatus_PENDING.String(), Message: "VNPay return received"}, nil
}

func (s *service) RefundPayment(context.Context, *dto.RefundPaymentInput) (*dto.RefundPaymentResponse, error) {
	return nil, s.grpc.Unimplemented("Refund payment sẽ được nối với payment gateway ở batch tiếp theo")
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
		PaymentId:         result.PaymentId.String(),
		OrderId:           result.OrderId.String(),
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
		PaymentId:         result.PaymentId.String(),
		OrderId:           result.OrderId.String(),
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
		PaymentId:         result.PaymentId.String(),
		OrderId:           result.OrderId.String(),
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

func paymentResponsesFromListPaymentsResults(results []*dto.ListPaymentsResult) []*dto.PaymentResponse {
	payments := make([]*dto.PaymentResponse, 0, len(results))
	for _, result := range results {
		if result == nil {
			continue
		}
		payments = append(payments, &dto.PaymentResponse{
			PaymentId:         result.PaymentId.String(),
			OrderId:           result.OrderId.String(),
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
		PaymentId:         result.PaymentId.String(),
		OrderId:           result.OrderId.String(),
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
		PaymentId:         result.PaymentId.String(),
		OrderId:           result.OrderId.String(),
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

func paymentResponseFromUpdatePaymentVNPayFieldsByOrderIdResult(result *dto.UpdatePaymentVNPayFieldsByOrderIdResult) *dto.PaymentResponse {
	if result == nil {
		return nil
	}
	return &dto.PaymentResponse{
		PaymentId:         result.PaymentId.String(),
		OrderId:           result.OrderId.String(),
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

func paymentResponseFromSoftDeletePaymentByIdResult(result *dto.SoftDeletePaymentByIdResult) *dto.PaymentResponse {
	if result == nil {
		return nil
	}
	return &dto.PaymentResponse{
		PaymentId:         result.PaymentId.String(),
		OrderId:           result.OrderId.String(),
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
		PaymentId:         result.PaymentId.String(),
		OrderId:           result.OrderId.String(),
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
