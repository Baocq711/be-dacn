package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/order-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/db"
)

type Repository interface {
	CreatePayment(context.Context, *dto.CreatePaymentParams) (*dto.CreatePaymentResult, error)
	GetPaymentById(context.Context, *dto.GetPaymentByIdParams) (*dto.PaymentResponse, error)
	GetPaymentByOrderId(context.Context, *dto.GetPaymentByOrderIdParams) (*dto.PaymentResponse, error)
	ListPayments(context.Context, *dto.ListPaymentsParams) ([]*dto.PaymentResponse, error)
	CountPayments(context.Context, *dto.CountPaymentsParams) (int64, error)
	UpdatePaymentMethodByOrderId(context.Context, *dto.UpdatePaymentMethodByOrderIdParams) (*dto.PaymentResponse, error)
	UpdatePaymentStatusById(context.Context, *dto.UpdatePaymentStatusByIdParams) (*dto.PaymentResponse, error)
	UpdatePaymentVnpayFieldsByOrderId(context.Context, *dto.UpdatePaymentVnpayFieldsByOrderIdParams) (*dto.PaymentResponse, error)
	SoftDeletePaymentById(context.Context, *dto.SoftDeletePaymentByIdParams) (*dto.PaymentResponse, error)
	RestorePaymentById(context.Context, *dto.RestorePaymentByIdParams) (*dto.PaymentResponse, error)
	GetPaymentByTxnRef(context.Context, *dto.GetPaymentByTxnRefParams) (*dto.PaymentResponse, error)
	SetPaymentTxnRefAndExpiry(context.Context, *dto.SetPaymentTxnRefAndExpiryParams) (*dto.PaymentResponse, error)
}

type repository struct {
	q      sqlc.Querier
	mapper dto.RepositoryMapper
}

func NewRepository(q sqlc.Querier, mapper dto.RepositoryMapper) Repository {
	return &repository{q: q, mapper: mapper}
}

func (r *repository) CreatePayment(ctx context.Context, params *dto.CreatePaymentParams) (*dto.CreatePaymentResult, error) {
	res, err := r.q.CreatePayment(ctx, r.mapper.ToCreatePaymentParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToCreatePaymentResult(res), nil
}

func (r *repository) GetPaymentById(ctx context.Context, params *dto.GetPaymentByIdParams) (*dto.PaymentResponse, error) {
	res, err := r.q.GetPaymentById(ctx, r.mapper.ToGetPaymentByIdParams(params))
	if dbError := mapPaymentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return paymentResponseFromGetPaymentByIdResult(r.mapper.ToGetPaymentByIdResult(res)), nil
}

func (r *repository) GetPaymentByOrderId(ctx context.Context, params *dto.GetPaymentByOrderIdParams) (*dto.PaymentResponse, error) {
	res, err := r.q.GetPaymentByOrderId(ctx, r.mapper.ToGetPaymentByOrderIdParams(params))
	if dbError := mapPaymentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return paymentResponseFromGetPaymentByOrderIdResult(r.mapper.ToGetPaymentByOrderIdResult(res)), nil
}

func (r *repository) ListPayments(ctx context.Context, params *dto.ListPaymentsParams) ([]*dto.PaymentResponse, error) {
	rows, err := r.q.ListPayments(ctx, r.mapper.ToListPaymentsParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}
	return paymentResponsesFromListPaymentsResults(mapListPaymentResults(r.mapper, rows)), nil
}

func (r *repository) CountPayments(ctx context.Context, params *dto.CountPaymentsParams) (int64, error) {
	res, err := r.q.CountPayments(ctx, r.mapper.ToCountPaymentsParams(params))
	return res, db.HandleDBError(err)
}

func (r *repository) UpdatePaymentMethodByOrderId(ctx context.Context, params *dto.UpdatePaymentMethodByOrderIdParams) (*dto.PaymentResponse, error) {
	res, err := r.q.UpdatePaymentMethodByOrderId(ctx, r.mapper.ToUpdatePaymentMethodByOrderIdParams(params))
	if dbError := mapPaymentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return paymentResponseFromUpdatePaymentMethodByOrderIdResult(r.mapper.ToUpdatePaymentMethodByOrderIdResult(res)), nil
}

func (r *repository) UpdatePaymentStatusById(ctx context.Context, params *dto.UpdatePaymentStatusByIdParams) (*dto.PaymentResponse, error) {
	res, err := r.q.UpdatePaymentStatusById(ctx, r.mapper.ToUpdatePaymentStatusByIdParams(params))
	if dbError := mapPaymentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return paymentResponseFromUpdatePaymentStatusByIdResult(r.mapper.ToUpdatePaymentStatusByIdResult(res)), nil
}

func (r *repository) UpdatePaymentVnpayFieldsByOrderId(ctx context.Context, params *dto.UpdatePaymentVnpayFieldsByOrderIdParams) (*dto.PaymentResponse, error) {
	res, err := r.q.UpdatePaymentVnpayFieldsByOrderId(ctx, r.mapper.ToUpdatePaymentVnpayFieldsByOrderIdParams(params))
	if dbError := mapPaymentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return paymentResponseFromUpdatePaymentVnpayFieldsByOrderIdResult(r.mapper.ToUpdatePaymentVnpayFieldsByOrderIdResult(res)), nil
}

func (r *repository) SoftDeletePaymentById(ctx context.Context, params *dto.SoftDeletePaymentByIdParams) (*dto.PaymentResponse, error) {
	res, err := r.q.SoftDeletePaymentById(ctx, r.mapper.ToSoftDeletePaymentByIdParams(params))
	if dbError := mapPaymentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return paymentResponseFromSoftDeletePaymentByIdResult(r.mapper.ToSoftDeletePaymentByIdResult(res)), nil
}

func (r *repository) RestorePaymentById(ctx context.Context, params *dto.RestorePaymentByIdParams) (*dto.PaymentResponse, error) {
	res, err := r.q.RestorePaymentById(ctx, r.mapper.ToRestorePaymentByIdParams(params))
	if dbError := mapPaymentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return paymentResponseFromRestorePaymentByIdResult(r.mapper.ToRestorePaymentByIdResult(res)), nil
}

func (r *repository) GetPaymentByTxnRef(ctx context.Context, params *dto.GetPaymentByTxnRefParams) (*dto.PaymentResponse, error) {
	res, err := r.q.GetPaymentByTxnRef(ctx, r.mapper.ToGetPaymentByTxnRefParams(params))
	if dbError := mapPaymentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return paymentResponseFromGetPaymentByTxnRefResult(r.mapper.ToGetPaymentByTxnRefResult(res)), nil
}

func (r *repository) SetPaymentTxnRefAndExpiry(ctx context.Context, params *dto.SetPaymentTxnRefAndExpiryParams) (*dto.PaymentResponse, error) {
	res, err := r.q.SetPaymentTxnRefAndExpiry(ctx, r.mapper.ToSetPaymentTxnRefAndExpiryParams(params))
	if dbError := mapPaymentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return paymentResponseFromSetPaymentTxnRefAndExpiryResult(r.mapper.ToSetPaymentTxnRefAndExpiryResult(res)), nil
}

func mapPaymentNotFound(err error) error {
	dbError := db.HandleDBError(err)
	if dbError == nil {
		return nil
	}
	if errors.Is(dbError, db.ErrNotFound) {
		return ErrPaymentNotFound
	}
	return dbError
}

func mapListPaymentResults(mapper dto.RepositoryMapper, rows []*sqlc.ListPaymentsRow) []*dto.ListPaymentsResult {
	results := make([]*dto.ListPaymentsResult, 0, len(rows))
	for _, row := range rows {
		results = append(results, mapper.ToListPaymentsResult(row))
	}
	return results
}
