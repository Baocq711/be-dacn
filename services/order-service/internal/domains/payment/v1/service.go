package v1

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Baocq711/be-dacn/order-service/generated/sqlc"
	loyaltyV1 "github.com/Baocq711/be-dacn/order-service/internal/clients/loyalty/v1"
	orderDtoV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/order/v1/dto"
	orderEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/order/v1/enum"
	"github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/dto"
	"github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/enum"
	"github.com/Baocq711/be-dacn/order-service/internal/platform/db"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/vnpay"
	"github.com/google/uuid"
)

const loyaltyReferenceTypeOrder = "order"

type ServiceDeps struct {
	Repository             Repository
	RepositoryMapper       dto.RepositoryMapper
	OrderRepositoryFactory OrderRepositoryFactory
	OrderRepository        OrderRepository
	LoyaltyClient          loyaltyV1.Client
	Tx                     db.TxManager
	Grpc                   *grpc.Error
	VnpayClient            *vnpay.Client
	VnpayFrontendReturnUrl string
	Logger                 *logger.Logger
}

type OrderRepository interface {
	GetOrderById(context.Context, *orderDtoV1.GetOrderByIdParams) (*orderDtoV1.GetOrderByIdResult, error)
	UpdateOrderStatusById(context.Context, *orderDtoV1.UpdateOrderStatusByIdParams) (*orderDtoV1.UpdateOrderStatusByIdResult, error)
	CreateOrderStatusHistory(context.Context, *orderDtoV1.CreateOrderStatusHistoryParams) error
}

type OrderRepositoryFactory func(sqlc.Querier) OrderRepository

type Service interface {
	GetPayment(context.Context, *dto.GetPaymentInput, metadata.RequestMetadata) (*dto.GetPaymentResponse, error)
	GetPaymentByOrderId(context.Context, *dto.GetPaymentByOrderIdInput, metadata.RequestMetadata) (*dto.GetPaymentByOrderIdResponse, error)
	ListPayments(context.Context, *dto.ListPaymentsInput, metadata.RequestMetadata) (*dto.ListPaymentsResponse, error)
	UpdatePaymentMethod(context.Context, *dto.UpdatePaymentMethodInput, metadata.RequestMetadata) (*dto.UpdatePaymentMethodResponse, error)
	UpdatePaymentStatus(context.Context, *dto.UpdatePaymentStatusInput, metadata.RequestMetadata) (*dto.UpdatePaymentStatusResponse, error)
	RetryPayment(context.Context, *dto.RetryPaymentInput, metadata.RequestMetadata) (*dto.RetryPaymentResponse, error)
	SoftDeletePayment(context.Context, *dto.SoftDeletePaymentInput, metadata.RequestMetadata) (*dto.SoftDeletePaymentResponse, error)
	RestorePayment(context.Context, *dto.RestorePaymentInput, metadata.RequestMetadata) (*dto.RestorePaymentResponse, error)
	CreatePaymentUrl(context.Context, *dto.CreatePaymentUrlInput, metadata.RequestMetadata) (*dto.CreatePaymentUrlResponse, error)
	VnpayIpn(context.Context, *dto.VnpayIpnInput, metadata.RequestMetadata) (*dto.VnpayIpnResponse, error)
	VnpayReturn(context.Context, *dto.VnpayReturnInput, metadata.RequestMetadata) (*dto.VnpayReturnResponse, error)
	RefundPayment(context.Context, *dto.RefundPaymentInput, metadata.RequestMetadata) (*dto.RefundPaymentResponse, error)
}

type service struct {
	repository             Repository
	repositoryMapper       dto.RepositoryMapper
	orderRepositoryFactory OrderRepositoryFactory
	orderRepository        OrderRepository
	loyaltyClient          loyaltyV1.Client
	tx                     db.TxManager
	grpc                   *grpc.Error
	vnpayClient            *vnpay.Client
	vnpayFrontendReturnUrl string
	logger                 *logger.Logger
}

func NewService(deps ServiceDeps) Service {
	return &service{
		repository:             deps.Repository,
		repositoryMapper:       deps.RepositoryMapper,
		orderRepositoryFactory: deps.OrderRepositoryFactory,
		orderRepository:        deps.OrderRepository,
		loyaltyClient:          deps.LoyaltyClient,
		tx:                     deps.Tx,
		grpc:                   deps.Grpc,
		vnpayClient:            deps.VnpayClient,
		vnpayFrontendReturnUrl: deps.VnpayFrontendReturnUrl,
		logger:                 deps.Logger,
	}
}

// refundLoyaltyPoints reverses any loyalty points the user redeemed against this order.
// Side-effect, best-effort: failure must NOT block the payment refund flow.
func (s *service) refundLoyaltyPoints(ctx context.Context, orderId uuid.UUID) {
	if s.loyaltyClient == nil || s.orderRepository == nil {
		return
	}
	order, err := s.orderRepository.GetOrderById(ctx, &orderDtoV1.GetOrderByIdParams{OrderId: orderId})
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("Lỗi lấy đơn hàng để hoàn điểm loyalty",
				logger.Attr("orderId", orderId.String()),
				logger.Attr("error", err),
			)
		}
		return
	}
	if order.PointDiscount <= 0 {
		return
	}
	if _, err := s.loyaltyClient.RefundPoints(ctx, &loyaltyV1.RefundPointsRequest{
		UserId:        order.UserId,
		ReferenceType: loyaltyReferenceTypeOrder,
		ReferenceId:   orderId,
	}); err != nil && s.logger != nil {
		s.logger.Warn("Lỗi hoàn điểm loyalty khi refund payment",
			logger.Attr("orderId", orderId.String()),
			logger.Attr("userId", order.UserId.String()),
			logger.Attr("error", err),
		)
	}
}

func (s *service) GetPayment(ctx context.Context, input *dto.GetPaymentInput, md metadata.RequestMetadata) (*dto.GetPaymentResponse, error) {
	payment, err := s.repository.GetPaymentById(ctx, &dto.GetPaymentByIdParams{
		PaymentId:      input.PaymentId,
		IncludeDeleted: input.IncludeDeleted != nil && *input.IncludeDeleted,
	})
	if err != nil {
		if errors.Is(err, ErrPaymentNotFound) {
			return nil, s.grpc.NotFound("Thanh toán không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý thanh toán")
	}

	return &dto.GetPaymentResponse{
		Payment: &dto.PaymentResponse{
			PaymentId:         payment.PaymentId,
			OrderId:           payment.OrderId,
			Amount:            payment.Amount,
			Status:            payment.Status,
			PaymentMethod:     payment.PaymentMethod,
			TransactionNo:     payment.TransactionNo,
			BankCode:          payment.BankCode,
			CardType:          payment.CardType,
			TxnRef:            payment.TxnRef,
			VnpayResponseCode: payment.VnpayResponseCode,
			CreatedAt:         &payment.CreatedAt,
			UpdatedAt:         &payment.UpdatedAt,
			DeletedAt:         payment.DeletedAt,
			PaidAt:            payment.PaidAt,
		},
	}, nil
}

func (s *service) GetPaymentByOrderId(ctx context.Context, input *dto.GetPaymentByOrderIdInput, md metadata.RequestMetadata) (*dto.GetPaymentByOrderIdResponse, error) {
	payment, err := s.repository.GetPaymentByOrderId(ctx, &dto.GetPaymentByOrderIdParams{
		OrderId:        input.OrderId,
		IncludeDeleted: input.IncludeDeleted != nil && *input.IncludeDeleted,
	})
	if err != nil {
		if errors.Is(err, ErrPaymentNotFound) {
			return nil, s.grpc.NotFound("Thanh toán không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý thanh toán")
	}

	return &dto.GetPaymentByOrderIdResponse{
		Payment: &dto.PaymentResponse{
			PaymentId:         payment.PaymentId,
			OrderId:           payment.OrderId,
			Amount:            payment.Amount,
			Status:            payment.Status,
			PaymentMethod:     payment.PaymentMethod,
			TransactionNo:     payment.TransactionNo,
			BankCode:          payment.BankCode,
			CardType:          payment.CardType,
			TxnRef:            payment.TxnRef,
			VnpayResponseCode: payment.VnpayResponseCode,
			CreatedAt:         &payment.CreatedAt,
			UpdatedAt:         &payment.UpdatedAt,
			DeletedAt:         payment.DeletedAt,
			PaidAt:            payment.PaidAt,
		},
	}, nil
}

func (s *service) ListPayments(ctx context.Context, input *dto.ListPaymentsInput, md metadata.RequestMetadata) (*dto.ListPaymentsResponse, error) {
	var page, limit int64 = 1, 10
	order := "DESC"
	if p := input.PaginationRequest; p != nil {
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
	offset := (page - 1) * limit

	orderBy := "created_at"
	if input.OrderBy != nil && *input.OrderBy != "" {
		orderBy = *input.OrderBy
	}
	includeDeleted := input.IncludeDeleted != nil && *input.IncludeDeleted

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

	totalPages := (total + limit - 1) / limit

	paymentsResponse := make([]*dto.PaymentResponse, 0, len(payments))
	for _, p := range payments {
		paymentsResponse = append(paymentsResponse, &dto.PaymentResponse{
			PaymentId:         p.PaymentId,
			OrderId:           p.OrderId,
			Amount:            p.Amount,
			Status:            p.Status,
			PaymentMethod:     p.PaymentMethod,
			TransactionNo:     p.TransactionNo,
			BankCode:          p.BankCode,
			CardType:          p.CardType,
			TxnRef:            p.TxnRef,
			VnpayResponseCode: p.VnpayResponseCode,
			CreatedAt:         &p.CreatedAt,
			UpdatedAt:         &p.UpdatedAt,
			DeletedAt:         p.DeletedAt,
			PaidAt:            p.PaidAt,
		})
	}

	return &dto.ListPaymentsResponse{
		Payments: paymentsResponse,
		PaginationResponse: &grpcDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  total,
			TotalPages:  totalPages,
		},
	}, nil
}

func (s *service) UpdatePaymentMethod(ctx context.Context, input *dto.UpdatePaymentMethodInput, md metadata.RequestMetadata) (*dto.UpdatePaymentMethodResponse, error) {
	payment, err := s.repository.UpdatePaymentMethodByOrderId(ctx, &dto.UpdatePaymentMethodByOrderIdParams{
		OrderId:       input.OrderId,
		PaymentMethod: input.PaymentMethod,
	})
	if err != nil {
		if errors.Is(err, ErrPaymentNotFound) {
			return nil, s.grpc.NotFound("Thanh toán không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý thanh toán")
	}

	return &dto.UpdatePaymentMethodResponse{
		Payment: &dto.PaymentResponse{
			PaymentId:         payment.PaymentId,
			OrderId:           payment.OrderId,
			Amount:            payment.Amount,
			Status:            payment.Status,
			PaymentMethod:     payment.PaymentMethod,
			TransactionNo:     payment.TransactionNo,
			BankCode:          payment.BankCode,
			CardType:          payment.CardType,
			TxnRef:            payment.TxnRef,
			VnpayResponseCode: payment.VnpayResponseCode,
			CreatedAt:         &payment.CreatedAt,
			UpdatedAt:         &payment.UpdatedAt,
			DeletedAt:         payment.DeletedAt,
			PaidAt:            payment.PaidAt,
		},
	}, nil
}

func (s *service) UpdatePaymentStatus(ctx context.Context, input *dto.UpdatePaymentStatusInput, md metadata.RequestMetadata) (*dto.UpdatePaymentStatusResponse, error) {
	existing, err := s.repository.GetPaymentById(ctx, &dto.GetPaymentByIdParams{PaymentId: input.PaymentId})
	if err != nil {
		if errors.Is(err, ErrPaymentNotFound) {
			return nil, s.grpc.NotFound("Thanh toán không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý thanh toán")
	}
	if !enum.CanTransitionPayment(existing.Status, input.Status) {
		return nil, s.grpc.FailedPrecondition(fmt.Sprintf("Không thể chuyển trạng thái thanh toán %s → %s", existing.Status, input.Status))
	}

	payment, err := s.repository.UpdatePaymentStatusById(ctx, &dto.UpdatePaymentStatusByIdParams{
		PaymentId:  input.PaymentId,
		Status:     input.Status,
		FromStatus: existing.Status,
	})
	if err != nil {
		if errors.Is(err, ErrPaymentNotFound) {
			return nil, s.grpc.NotFound("Thanh toán không tồn tại")
		}
		if errors.Is(err, ErrInvalidStatusTransition) {
			return nil, s.grpc.FailedPrecondition("Thanh toán đã được cập nhật trạng thái bởi tiến trình khác")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý thanh toán")
	}

	return &dto.UpdatePaymentStatusResponse{
		Payment: &dto.PaymentResponse{
			PaymentId:         payment.PaymentId,
			OrderId:           payment.OrderId,
			Amount:            payment.Amount,
			Status:            payment.Status,
			PaymentMethod:     payment.PaymentMethod,
			TransactionNo:     payment.TransactionNo,
			BankCode:          payment.BankCode,
			CardType:          payment.CardType,
			TxnRef:            payment.TxnRef,
			VnpayResponseCode: payment.VnpayResponseCode,
			CreatedAt:         &payment.CreatedAt,
			UpdatedAt:         &payment.UpdatedAt,
			DeletedAt:         payment.DeletedAt,
			PaidAt:            payment.PaidAt,
		},
	}, nil
}

func (s *service) RetryPayment(ctx context.Context, input *dto.RetryPaymentInput, md metadata.RequestMetadata) (*dto.RetryPaymentResponse, error) {
	if input.PaymentMethod != nil && *input.PaymentMethod == enum.PaymentMethodVNPAY {
		payment, err := s.repository.UpdatePaymentMethodByOrderId(ctx, &dto.UpdatePaymentMethodByOrderIdParams{
			OrderId:       input.OrderId,
			PaymentMethod: *input.PaymentMethod,
		})
		if err != nil {
			if errors.Is(err, ErrPaymentNotFound) {
				return nil, s.grpc.NotFound("Thanh toán không tồn tại")
			}
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý thanh toán")
		}
		return &dto.RetryPaymentResponse{
			Payment: &dto.PaymentResponse{
				PaymentId:         payment.PaymentId,
				OrderId:           payment.OrderId,
				Amount:            payment.Amount,
				Status:            payment.Status,
				PaymentMethod:     payment.PaymentMethod,
				TransactionNo:     payment.TransactionNo,
				BankCode:          payment.BankCode,
				CardType:          payment.CardType,
				TxnRef:            payment.TxnRef,
				VnpayResponseCode: payment.VnpayResponseCode,
				CreatedAt:         &payment.CreatedAt,
				UpdatedAt:         &payment.UpdatedAt,
				DeletedAt:         payment.DeletedAt,
				PaidAt:            payment.PaidAt,
			},
		}, nil
	}

	payment, err := s.repository.GetPaymentByOrderId(ctx, &dto.GetPaymentByOrderIdParams{OrderId: input.OrderId})
	if err != nil {
		if errors.Is(err, ErrPaymentNotFound) {
			return nil, s.grpc.NotFound("Thanh toán không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý thanh toán")
	}

	if payment.Status == enum.PaymentStatusPAID || payment.Status == enum.PaymentStatusREFUNDED {
		return nil, s.grpc.FailedPrecondition("Không thể thanh toán lại giao dịch đã hoàn tất hoặc đã hoàn tiền")
	}

	if payment.Status != enum.PaymentStatusPENDING {
		if !enum.CanTransitionPayment(payment.Status, enum.PaymentStatusPENDING) {
			return nil, s.grpc.FailedPrecondition(fmt.Sprintf("Không thể chuyển trạng thái thanh toán %s → PENDING", payment.Status))
		}
		payment, err := s.repository.UpdatePaymentStatusById(ctx, &dto.UpdatePaymentStatusByIdParams{
			PaymentId:  payment.PaymentId,
			Status:     enum.PaymentStatusPENDING,
			FromStatus: payment.Status,
		})
		if err != nil {
			if errors.Is(err, ErrPaymentNotFound) {
				return nil, s.grpc.NotFound("Thanh toán không tồn tại")
			}
			if errors.Is(err, ErrInvalidStatusTransition) {
				return nil, s.grpc.FailedPrecondition("Thanh toán đã được cập nhật trạng thái bởi tiến trình khác")
			}
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý thanh toán")
		}
		return &dto.RetryPaymentResponse{
			Payment: &dto.PaymentResponse{
				PaymentId:         payment.PaymentId,
				OrderId:           payment.OrderId,
				Amount:            payment.Amount,
				Status:            payment.Status,
				PaymentMethod:     payment.PaymentMethod,
				TransactionNo:     payment.TransactionNo,
				BankCode:          payment.BankCode,
				CardType:          payment.CardType,
				TxnRef:            payment.TxnRef,
				VnpayResponseCode: payment.VnpayResponseCode,
				CreatedAt:         &payment.CreatedAt,
				UpdatedAt:         &payment.UpdatedAt,
				DeletedAt:         payment.DeletedAt,
				PaidAt:            payment.PaidAt,
			},
		}, nil
	}

	return &dto.RetryPaymentResponse{
		Payment: &dto.PaymentResponse{
			PaymentId:         payment.PaymentId,
			OrderId:           payment.OrderId,
			Amount:            payment.Amount,
			Status:            payment.Status,
			PaymentMethod:     payment.PaymentMethod,
			TransactionNo:     payment.TransactionNo,
			BankCode:          payment.BankCode,
			CardType:          payment.CardType,
			TxnRef:            payment.TxnRef,
			VnpayResponseCode: payment.VnpayResponseCode,
			CreatedAt:         &payment.CreatedAt,
			UpdatedAt:         &payment.UpdatedAt,
			DeletedAt:         payment.DeletedAt,
			PaidAt:            payment.PaidAt,
		},
	}, nil
}

func (s *service) SoftDeletePayment(ctx context.Context, input *dto.SoftDeletePaymentInput, md metadata.RequestMetadata) (*dto.SoftDeletePaymentResponse, error) {
	payment, err := s.repository.SoftDeletePaymentById(ctx, &dto.SoftDeletePaymentByIdParams{PaymentId: input.PaymentId})
	if err != nil {
		if errors.Is(err, ErrPaymentNotFound) {
			return nil, s.grpc.NotFound("Thanh toán không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý thanh toán")
	}

	return &dto.SoftDeletePaymentResponse{
		Payment: &dto.PaymentResponse{
			PaymentId:         payment.PaymentId,
			OrderId:           payment.OrderId,
			Amount:            payment.Amount,
			Status:            payment.Status,
			PaymentMethod:     payment.PaymentMethod,
			TransactionNo:     payment.TransactionNo,
			BankCode:          payment.BankCode,
			CardType:          payment.CardType,
			TxnRef:            payment.TxnRef,
			VnpayResponseCode: payment.VnpayResponseCode,
			CreatedAt:         &payment.CreatedAt,
			UpdatedAt:         &payment.UpdatedAt,
			DeletedAt:         payment.DeletedAt,
			PaidAt:            payment.PaidAt,
		},
	}, nil
}

func (s *service) RestorePayment(ctx context.Context, input *dto.RestorePaymentInput, md metadata.RequestMetadata) (*dto.RestorePaymentResponse, error) {
	payment, err := s.repository.RestorePaymentById(ctx, &dto.RestorePaymentByIdParams{
		PaymentId: input.PaymentId,
	})
	if err != nil {
		if errors.Is(err, ErrPaymentNotFound) {
			return nil, s.grpc.NotFound("Thanh toán không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý thanh toán")
	}

	return &dto.RestorePaymentResponse{
		Payment: &dto.PaymentResponse{
			PaymentId:         payment.PaymentId,
			OrderId:           payment.OrderId,
			Amount:            payment.Amount,
			Status:            payment.Status,
			PaymentMethod:     payment.PaymentMethod,
			TransactionNo:     payment.TransactionNo,
			BankCode:          payment.BankCode,
			CardType:          payment.CardType,
			TxnRef:            payment.TxnRef,
			VnpayResponseCode: payment.VnpayResponseCode,
			CreatedAt:         &payment.CreatedAt,
			UpdatedAt:         &payment.UpdatedAt,
			DeletedAt:         payment.DeletedAt,
			PaidAt:            payment.PaidAt,
		},
	}, nil
}

func (s *service) CreatePaymentUrl(ctx context.Context, input *dto.CreatePaymentUrlInput, md metadata.RequestMetadata) (*dto.CreatePaymentUrlResponse, error) {
	if s.vnpayClient == nil {
		return nil, s.grpc.Unimplemented("Chưa cấu hình Vnpay client")
	}

	payment, err := s.repository.GetPaymentByOrderId(
		ctx,
		&dto.GetPaymentByOrderIdParams{
			OrderId: input.OrderId,
		})
	if err != nil {
		if errors.Is(err, ErrPaymentNotFound) {
			return nil, s.grpc.NotFound("Thanh toán không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý thanh toán")
	}

	if payment.PaymentMethod != enum.PaymentMethodVNPAY {
		return nil, s.grpc.FailedPrecondition("Phương thức thanh toán không phải Vnpay")
	}
	if payment.Status != enum.PaymentStatusPENDING {
		return nil, s.grpc.FailedPrecondition("Thanh toán không ở trạng thái chờ xử lý")
	}

	locale := input.Locale
	if locale == "" {
		locale = "vn"
	}

	// Idempotent: if a TxnRef was issued and is still within its expiry window,
	// re-derive the VNPay URL from it instead of generating a new one. Two
	// concurrent "Pay" clicks must produce the same URL — otherwise paying via
	// the first URL would leave the DB pointing at the second TxnRef and the
	// IPN would fail to look up the payment.
	now := time.Now()
	if payment.TxnRef != nil && payment.UrlExpiresAt != nil && payment.UrlExpiresAt.After(now) {
		reusedUrl := s.vnpayClient.CreatePaymentUrl(vnpay.CreatePaymentUrlParams{
			Amount:    payment.Amount,
			OrderId:   payment.OrderId.String(),
			TxnRef:    *payment.TxnRef,
			IpAddr:    md.IP,
			Locale:    locale,
			OrderInfo: fmt.Sprintf("Thanh toan don hang %s", payment.OrderId.String()),
			ReturnUrl: input.ReturnUrl,
		})
		return &dto.CreatePaymentUrlResponse{PaymentUrl: reusedUrl}, nil
	}

	txnRef, err := uuid.NewV7()
	if err != nil {
		return nil, s.grpc.Internal("Không thể tạo transaction reference")
	}

	paymentUrl := s.vnpayClient.CreatePaymentUrl(vnpay.CreatePaymentUrlParams{
		Amount:    payment.Amount,
		OrderId:   payment.OrderId.String(),
		TxnRef:    txnRef.String(),
		IpAddr:    md.IP,
		Locale:    locale,
		OrderInfo: fmt.Sprintf("Thanh toan don hang %s", payment.OrderId.String()),
		ReturnUrl: input.ReturnUrl,
	})

	expiresAt := now.Add(15 * time.Minute)
	_, err = s.repository.SetPaymentTxnRefAndExpiry(ctx, &dto.SetPaymentTxnRefAndExpiryParams{
		OrderId:      input.OrderId,
		TxnRef:       txnRef.String(),
		UrlExpiresAt: expiresAt,
	})
	if err != nil {
		if errors.Is(err, ErrPaymentNotFound) {
			return nil, s.grpc.NotFound("Thanh toán không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý thanh toán")
	}

	return &dto.CreatePaymentUrlResponse{PaymentUrl: paymentUrl}, nil
}

// ipnProcessedStatus maps a VNPay IPN response code to a stable string we
// store in vnpay_ipn_logs.processed_status for later debugging.
func ipnProcessedStatus(rspCode string) string {
	switch rspCode {
	case vnpay.IpnSuccess.FormatNumber():
		return "Success"
	case vnpay.IpnOrderNotFound.FormatNumber():
		return "OrderNotFound"
	case vnpay.IpnAlreadyUpdated.FormatNumber():
		return "AlreadyUpdated"
	case vnpay.IpnInvalidAmount.FormatNumber():
		return "InvalidAmount"
	case vnpay.IpnInvalidHash.FormatNumber():
		return "InvalidHash"
	default:
		return "InternalError"
	}
}

func (s *service) VnpayIpn(ctx context.Context, input *dto.VnpayIpnInput, md metadata.RequestMetadata) (resp *dto.VnpayIpnResponse, err error) {
	sigValid := false
	defer func() {
		// Best-effort audit log. Failure to write the log must not
		// affect the IPN response — VNPay will retry on a non-`00` rsp.
		payload, marshalErr := json.Marshal(input)
		if marshalErr != nil {
			payload = []byte(`{"_marshal_error":true}`)
		}
		var txnRefPtr *string
		if input.TxnRef != "" {
			v := input.TxnRef
			txnRefPtr = &v
		}
		rspCode := ""
		if resp != nil {
			rspCode = resp.RspCode
		}
		_, _ = s.repository.InsertVnpayIpnLog(ctx, &dto.InsertVnpayIpnLogParams{
			TxnRef:          txnRefPtr,
			RawPayload:      payload,
			SignatureValid:  sigValid,
			ProcessedStatus: ipnProcessedStatus(rspCode),
			RspCode:         rspCode,
		})
	}()

	if s.vnpayClient == nil {
		return &dto.VnpayIpnResponse{RspCode: vnpay.IpnUnknownError.FormatNumber(), Message: "Vnpay client not configured"}, nil
	}

	if !s.vnpayClient.VerifySignature(vnpay.Return{
		Amount:            input.Amount,
		BankCode:          input.BankCode,
		BankTranNo:        input.BankTranNo,
		CardType:          input.CardType,
		OrderInfo:         input.OrderInfo,
		PayDate:           input.PayDate,
		ResponseCode:      fmt.Sprintf("%02d", input.ResponseCode),
		SecureHash:        input.SecureHash,
		TmnCode:           input.TmnCode,
		TransactionNo:     fmt.Sprintf("%d", input.TransactionNo),
		TransactionStatus: fmt.Sprintf("%02d", input.TransactionStatus),
		TxnRef:            strings.ReplaceAll(input.TxnRef, "-", ""),
	}) {
		return &dto.VnpayIpnResponse{RspCode: vnpay.IpnInvalidHash.FormatNumber(), Message: "Invalid signature"}, nil
	}
	sigValid = true

	// Reject non-positive amounts before any DB lookup. Without this, a
	// $0 payment record paired with a $0 IPN would silently confirm an
	// order for free. Also defends against negative values from a
	// malformed or spoofed payload that somehow passed signature check.
	if input.Amount <= 0 {
		return &dto.VnpayIpnResponse{RspCode: vnpay.IpnInvalidAmount.FormatNumber(), Message: "Invalid amount"}, nil
	}

	payment, err := s.repository.GetPaymentByTxnRef(ctx, &dto.GetPaymentByTxnRefParams{TxnRef: input.TxnRef})
	if err != nil {
		if errors.Is(err, ErrPaymentNotFound) {
			return &dto.VnpayIpnResponse{RspCode: vnpay.IpnOrderNotFound.FormatNumber(), Message: "Order not found"}, nil
		}
		return &dto.VnpayIpnResponse{RspCode: vnpay.IpnUnknownError.FormatNumber(), Message: "Internal error"}, nil
	}

	if input.Amount/100 != payment.Amount {
		return &dto.VnpayIpnResponse{RspCode: vnpay.IpnInvalidAmount.FormatNumber(), Message: "Invalid amount"}, nil
	}

	if payment.Status == enum.PaymentStatusPAID || payment.Status == enum.PaymentStatusREFUNDED || payment.Status == enum.PaymentStatusFAILED {
		if payment.Status == enum.PaymentStatusPAID && s.tx != nil && s.orderRepositoryFactory != nil {
			err = s.tx.ExecTx(ctx, func(querier sqlc.Querier) error {
				orderRepository := s.orderRepositoryFactory(querier)
				order, err := orderRepository.GetOrderById(ctx, &orderDtoV1.GetOrderByIdParams{OrderId: payment.OrderId})
				if err != nil {
					return err
				}
				if order.Status != orderEnumV1.OrderStatusPENDING {
					return nil
				}

				confirmedStatus := orderEnumV1.OrderStatusCONFIRMED
				_, err = orderRepository.UpdateOrderStatusById(ctx, &orderDtoV1.UpdateOrderStatusByIdParams{
					OrderId:    payment.OrderId,
					Status:     confirmedStatus,
					FromStatus: order.Status,
				})
				if err != nil {
					return err
				}

				fromStatus := order.Status
				reason := "Thanh toán VNPAY thành công"
				return orderRepository.CreateOrderStatusHistory(ctx, &orderDtoV1.CreateOrderStatusHistoryParams{
					OrderId:    payment.OrderId,
					FromStatus: &fromStatus,
					ToStatus:   confirmedStatus,
					Reason:     &reason,
				})
			})
			if err != nil {
				return &dto.VnpayIpnResponse{RspCode: vnpay.IpnUnknownError.FormatNumber(), Message: "Internal error"}, nil
			}
		}
		return &dto.VnpayIpnResponse{RspCode: vnpay.IpnAlreadyUpdated.FormatNumber(), Message: "Order already updated"}, nil
	}

	err = s.tx.ExecTx(ctx, func(querier sqlc.Querier) error {
		paymentRepository := NewRepository(querier, s.repositoryMapper)

		if vnpay.ResponseCode(input.ResponseCode) == vnpay.ResponseCodeSuccess && vnpay.ResponseCode(input.TransactionStatus) == vnpay.ResponseCodeSuccess {
			paidStatus := enum.PaymentStatusPAID
			if !enum.CanTransitionPayment(payment.Status, paidStatus) {
				return ErrInvalidStatusTransition
			}
			transactionNo := input.TransactionNo
			bankCode := input.BankCode
			cardType := input.CardType
			payDate := input.PayDate
			_, err = paymentRepository.UpdatePaymentVnpayFieldsByOrderId(ctx, &dto.UpdatePaymentVnpayFieldsByOrderIdParams{
				OrderId:                payment.OrderId,
				Status:                 &paidStatus,
				FromStatus:             payment.Status,
				TransactionNo:          &transactionNo,
				BankCode:               &bankCode,
				CardType:               &cardType,
				VnpayResponseCode:      &input.ResponseCode,
				VnpayPayDate:           &payDate,
				VnpayTransactionStatus: &input.TransactionStatus,
			})
			if err != nil {
				return err
			}

			if s.orderRepositoryFactory == nil {
				return nil
			}

			orderRepository := s.orderRepositoryFactory(querier)
			order, err := orderRepository.GetOrderById(ctx, &orderDtoV1.GetOrderByIdParams{OrderId: payment.OrderId})
			if err != nil {
				return err
			}
			if order.Status != orderEnumV1.OrderStatusPENDING {
				return nil
			}

			confirmedStatus := orderEnumV1.OrderStatusCONFIRMED
			_, err = orderRepository.UpdateOrderStatusById(ctx, &orderDtoV1.UpdateOrderStatusByIdParams{
				OrderId:    payment.OrderId,
				Status:     confirmedStatus,
				FromStatus: order.Status,
			})
			if err != nil {
				return err
			}

			fromStatus := order.Status
			reason := "Thanh toán VNPAY thành công"
			return orderRepository.CreateOrderStatusHistory(ctx, &orderDtoV1.CreateOrderStatusHistoryParams{
				OrderId:    payment.OrderId,
				FromStatus: &fromStatus,
				ToStatus:   confirmedStatus,
				Reason:     &reason,
			})
		}

		failedStatus := enum.PaymentStatusFAILED
		if !enum.CanTransitionPayment(payment.Status, failedStatus) {
			return ErrInvalidStatusTransition
		}
		_, err = paymentRepository.UpdatePaymentStatusById(ctx, &dto.UpdatePaymentStatusByIdParams{
			PaymentId:  payment.PaymentId,
			Status:     failedStatus,
			FromStatus: payment.Status,
		})
		return err
	})
	if err != nil {
		return &dto.VnpayIpnResponse{RspCode: vnpay.IpnUnknownError.FormatNumber(), Message: "Internal error"}, nil
	}
	return &dto.VnpayIpnResponse{RspCode: vnpay.IpnSuccess.FormatNumber(), Message: "Confirm Success"}, nil
}

func (s *service) VnpayReturn(ctx context.Context, input *dto.VnpayReturnInput, md metadata.RequestMetadata) (*dto.VnpayReturnResponse, error) {
	if s.vnpayClient == nil {
		return &dto.VnpayReturnResponse{
			Status:  enum.PaymentStatusPENDING.String(),
			Message: "Vnpay client not configured",
		}, nil
	}

	if !s.vnpayClient.VerifySignature(vnpay.Return{
		Amount:            input.Amount,
		BankCode:          input.BankCode,
		BankTranNo:        input.BankTranNo,
		CardType:          input.CardType,
		OrderInfo:         input.OrderInfo,
		PayDate:           input.PayDate,
		ResponseCode:      fmt.Sprintf("%02d", input.ResponseCode),
		SecureHash:        input.SecureHash,
		TmnCode:           input.TmnCode,
		TransactionNo:     fmt.Sprintf("%d", input.TransactionNo),
		TransactionStatus: fmt.Sprintf("%02d", input.TransactionStatus),
		TxnRef:            input.TxnRef,
	}) {
		return &dto.VnpayReturnResponse{
			Status:  enum.PaymentStatusFAILED.String(),
			Message: "Invalid signature",
		}, nil
	}

	if input.Amount <= 0 {
		return &dto.VnpayReturnResponse{
			Status:  enum.PaymentStatusFAILED.String(),
			Message: "Invalid amount",
		}, nil
	}

	txnRef := input.TxnRef
	payment, err := s.repository.GetPaymentByTxnRef(ctx, &dto.GetPaymentByTxnRefParams{TxnRef: txnRef})
	if err != nil {
		if errors.Is(err, ErrPaymentNotFound) {
			return &dto.VnpayReturnResponse{
				Status:  enum.PaymentStatusFAILED.String(),
				Message: "Order not found",
			}, nil
		}
		return &dto.VnpayReturnResponse{
			Status:  enum.PaymentStatusFAILED.String(),
			Message: "Internal error",
		}, nil
	}

	return &dto.VnpayReturnResponse{
		Status:  payment.Status.String(),
		OrderId: payment.OrderId,
		Amount:  payment.Amount,
		Message: "Vnpay return received",
	}, nil
}

func (s *service) RefundPayment(ctx context.Context, input *dto.RefundPaymentInput, md metadata.RequestMetadata) (*dto.RefundPaymentResponse, error) {
	payment, err := s.repository.GetPaymentByOrderId(ctx, &dto.GetPaymentByOrderIdParams{OrderId: input.OrderId})
	if err != nil {
		if errors.Is(err, ErrPaymentNotFound) {
			return nil, s.grpc.NotFound("Thanh toán không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý thanh toán")
	}

	if payment.PaymentMethod != enum.PaymentMethodVNPAY {
		return nil, s.grpc.FailedPrecondition("Phương thức thanh toán không phải Vnpay")
	}
	if payment.Status != enum.PaymentStatusPAID {
		return nil, s.grpc.FailedPrecondition("Chỉ có thể hoàn tiền giao dịch đã thanh toán")
	}

	transDate := ""
	if payment.VnpayPayDate != nil {
		transDate = payment.VnpayPayDate.String()
	}
	transactionNo := int64(0)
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
		IpAddr:        md.IP,
		TransDate:     transDate,
	})
	if err != nil {
		return nil, s.grpc.Internal("Lỗi kết nối Vnpay refund")
	}

	if vnpay.ResponseCode(refundResp.ResponseCode) != vnpay.ResponseCodeSuccess {
		return nil, s.grpc.FailedPrecondition(fmt.Sprintf("Vnpay refund thất bại: %s", refundResp.Message))
	}

	updated, err := s.repository.UpdatePaymentStatusById(ctx, &dto.UpdatePaymentStatusByIdParams{
		PaymentId:  payment.PaymentId,
		Status:     enum.PaymentStatusREFUNDED,
		FromStatus: payment.Status, // validated to be PAID above
	})
	if err != nil {
		if errors.Is(err, ErrPaymentNotFound) {
			return nil, s.grpc.NotFound("Thanh toán không tồn tại")
		}
		if errors.Is(err, ErrInvalidStatusTransition) {
			return nil, s.grpc.FailedPrecondition("Thanh toán đã được cập nhật trạng thái bởi tiến trình khác")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý thanh toán")
	}

	s.refundLoyaltyPoints(ctx, updated.OrderId)

	return &dto.RefundPaymentResponse{
		Payment: &dto.PaymentResponse{
			PaymentId:         updated.PaymentId,
			OrderId:           updated.OrderId,
			Amount:            updated.Amount,
			Status:            updated.Status,
			PaymentMethod:     updated.PaymentMethod,
			TransactionNo:     updated.TransactionNo,
			BankCode:          updated.BankCode,
			CardType:          updated.CardType,
			TxnRef:            updated.TxnRef,
			VnpayResponseCode: updated.VnpayResponseCode,
			CreatedAt:         &updated.CreatedAt,
			UpdatedAt:         &updated.UpdatedAt,
			DeletedAt:         updated.DeletedAt,
			PaidAt:            updated.PaidAt,
		},
	}, nil
}
