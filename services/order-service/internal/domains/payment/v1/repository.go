package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/order-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/db"
)

type Repository interface {
	CountPayments(context.Context, *dto.CountPaymentsParams) (int64, error)
	CreatePayment(context.Context, *dto.CreatePaymentParams) (*dto.CreatePaymentResult, error)
	GetPaymentById(context.Context, *dto.GetPaymentByIdParams) (*dto.GetPaymentByIdResult, error)
	GetPaymentByOrderId(context.Context, *dto.GetPaymentByOrderIdParams) (*dto.GetPaymentByOrderIdResult, error)
	ListPayments(context.Context, *dto.ListPaymentsParams) ([]*dto.ListPaymentsResult, error)
	RestorePaymentById(context.Context, *dto.RestorePaymentByIdParams) (*dto.RestorePaymentByIdResult, error)
	SoftDeletePaymentById(context.Context, *dto.SoftDeletePaymentByIdParams) (*dto.SoftDeletePaymentByIdResult, error)
	UpdatePaymentMethodByOrderId(context.Context, *dto.UpdatePaymentMethodByOrderIdParams) (*dto.UpdatePaymentMethodByOrderIdResult, error)
	UpdatePaymentStatusById(context.Context, *dto.UpdatePaymentStatusByIdParams) (*dto.UpdatePaymentStatusByIdResult, error)
	UpdatePaymentVnpayFieldsByOrderId(context.Context, *dto.UpdatePaymentVnpayFieldsByOrderIdParams) (*dto.UpdatePaymentVnpayFieldsByOrderIdResult, error)
	GetPaymentByTxnRef(context.Context, *dto.GetPaymentByTxnRefParams) (*dto.GetPaymentByTxnRefResult, error)
	SetPaymentTxnRefAndExpiry(context.Context, *dto.SetPaymentTxnRefAndExpiryParams) (*dto.SetPaymentTxnRefAndExpiryResult, error)
}

type repository struct {
	q      sqlc.Querier
	mapper dto.RepositoryMapper
}

func NewRepository(q sqlc.Querier, mapper dto.RepositoryMapper) Repository {
	return &repository{
		q:      q,
		mapper: mapper,
	}
}

func (r *repository) CreatePayment(ctx context.Context, params *dto.CreatePaymentParams) (*dto.CreatePaymentResult, error) {
	res, err := r.q.CreatePayment(ctx, r.mapper.ToCreatePaymentParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToCreatePaymentResult(res), nil
}

func (r *repository) GetPaymentById(ctx context.Context, params *dto.GetPaymentByIdParams) (*dto.GetPaymentByIdResult, error) {
	res, err := r.q.GetPaymentById(ctx, r.mapper.ToGetPaymentByIdParams(params))
	if dbError := mapPaymentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToGetPaymentByIdResult(res), nil
}

func (r *repository) GetPaymentByOrderId(ctx context.Context, params *dto.GetPaymentByOrderIdParams) (*dto.GetPaymentByOrderIdResult, error) {
	res, err := r.q.GetPaymentByOrderId(ctx, r.mapper.ToGetPaymentByOrderIdParams(params))
	if dbError := mapPaymentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToGetPaymentByOrderIdResult(res), nil
}

func (r *repository) ListPayments(ctx context.Context, params *dto.ListPaymentsParams) ([]*dto.ListPaymentsResult, error) {
	res, err := r.q.ListPayments(ctx, r.mapper.ToListPaymentsParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToListPaymentsResult(res), nil
}

func (r *repository) CountPayments(ctx context.Context, params *dto.CountPaymentsParams) (int64, error) {
	res, err := r.q.CountPayments(ctx, r.mapper.ToCountPaymentsParams(params))
	return res, db.HandleDBError(err)
}

func (r *repository) UpdatePaymentMethodByOrderId(ctx context.Context, params *dto.UpdatePaymentMethodByOrderIdParams) (*dto.UpdatePaymentMethodByOrderIdResult, error) {
	res, err := r.q.UpdatePaymentMethodByOrderId(ctx, r.mapper.ToUpdatePaymentMethodByOrderIdParams(params))
	if dbError := mapPaymentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToUpdatePaymentMethodByOrderIdResult(res), nil
}

func (r *repository) UpdatePaymentStatusById(ctx context.Context, params *dto.UpdatePaymentStatusByIdParams) (*dto.UpdatePaymentStatusByIdResult, error) {
	res, err := r.q.UpdatePaymentStatusById(ctx, r.mapper.ToUpdatePaymentStatusByIdParams(params))
	if dbError := mapPaymentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToUpdatePaymentStatusByIdResult(res), nil
}

func (r *repository) UpdatePaymentVnpayFieldsByOrderId(ctx context.Context, params *dto.UpdatePaymentVnpayFieldsByOrderIdParams) (*dto.UpdatePaymentVnpayFieldsByOrderIdResult, error) {
	res, err := r.q.UpdatePaymentVnpayFieldsByOrderId(ctx, r.mapper.ToUpdatePaymentVnpayFieldsByOrderIdParams(params))
	if dbError := mapPaymentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToUpdatePaymentVnpayFieldsByOrderIdResult(res), nil
}

func (r *repository) SoftDeletePaymentById(ctx context.Context, params *dto.SoftDeletePaymentByIdParams) (*dto.SoftDeletePaymentByIdResult, error) {
	res, err := r.q.SoftDeletePaymentById(ctx, r.mapper.ToSoftDeletePaymentByIdParams(params))
	if dbError := mapPaymentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToSoftDeletePaymentByIdResult(res), nil
}

func (r *repository) RestorePaymentById(ctx context.Context, params *dto.RestorePaymentByIdParams) (*dto.RestorePaymentByIdResult, error) {
	res, err := r.q.RestorePaymentById(ctx, r.mapper.ToRestorePaymentByIdParams(params))
	if dbError := mapPaymentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToRestorePaymentByIdResult(res), nil
}

func (r *repository) GetPaymentByTxnRef(ctx context.Context, params *dto.GetPaymentByTxnRefParams) (*dto.GetPaymentByTxnRefResult, error) {
	res, err := r.q.GetPaymentByTxnRef(ctx, r.mapper.ToGetPaymentByTxnRefParams(params))
	if dbError := mapPaymentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToGetPaymentByTxnRefResult(res), nil
}

func (r *repository) SetPaymentTxnRefAndExpiry(ctx context.Context, params *dto.SetPaymentTxnRefAndExpiryParams) (*dto.SetPaymentTxnRefAndExpiryResult, error) {
	res, err := r.q.SetPaymentTxnRefAndExpiry(ctx, r.mapper.ToSetPaymentTxnRefAndExpiryParams(params))
	if dbError := mapPaymentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToSetPaymentTxnRefAndExpiryResult(res), nil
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
