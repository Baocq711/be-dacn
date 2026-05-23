package v1

import (
	"context"
	"errors"
	"fmt"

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
	InsertVnpayIpnLog(context.Context, *dto.InsertVnpayIpnLogParams) (*dto.InsertVnpayIpnLogResult, error)
}

type repository struct {
	querier sqlc.Querier
	mapper  dto.RepositoryMapper
}

func NewRepository(querier sqlc.Querier, mapper dto.RepositoryMapper) Repository {
	return &repository{
		querier: querier,
		mapper:  mapper,
	}
}

func (r *repository) CreatePayment(ctx context.Context, params *dto.CreatePaymentParams) (*dto.CreatePaymentResult, error) {
	res, err := r.querier.CreatePayment(ctx, r.mapper.ToCreatePaymentParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToCreatePaymentResult(res), nil
}

func (r *repository) GetPaymentById(ctx context.Context, params *dto.GetPaymentByIdParams) (*dto.GetPaymentByIdResult, error) {
	res, err := r.querier.GetPaymentById(ctx, r.mapper.ToGetPaymentByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrPaymentNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToGetPaymentByIdResult(res), nil
}

func (r *repository) GetPaymentByOrderId(ctx context.Context, params *dto.GetPaymentByOrderIdParams) (*dto.GetPaymentByOrderIdResult, error) {
	res, err := r.querier.GetPaymentByOrderId(ctx, r.mapper.ToGetPaymentByOrderIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrPaymentNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToGetPaymentByOrderIdResult(res), nil
}

func (r *repository) ListPayments(ctx context.Context, params *dto.ListPaymentsParams) ([]*dto.ListPaymentsResult, error) {
	res, err := r.querier.ListPayments(ctx, r.mapper.ToListPaymentsParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToListPaymentsResult(res), nil
}

func (r *repository) CountPayments(ctx context.Context, params *dto.CountPaymentsParams) (int64, error) {
	res, err := r.querier.CountPayments(ctx, r.mapper.ToCountPaymentsParams(params))
	return res, db.HandleDBError(err)
}

func (r *repository) UpdatePaymentMethodByOrderId(ctx context.Context, params *dto.UpdatePaymentMethodByOrderIdParams) (*dto.UpdatePaymentMethodByOrderIdResult, error) {
	res, err := r.querier.UpdatePaymentMethodByOrderId(ctx, r.mapper.ToUpdatePaymentMethodByOrderIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrPaymentNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToUpdatePaymentMethodByOrderIdResult(res), nil
}

func (r *repository) UpdatePaymentStatusById(ctx context.Context, params *dto.UpdatePaymentStatusByIdParams) (*dto.UpdatePaymentStatusByIdResult, error) {
	res, err := r.querier.UpdatePaymentStatusById(ctx, r.mapper.ToUpdatePaymentStatusByIdParams(params))
	fmt.Printf("%+v\n", err)
	if dbError := db.HandleDBError(err); dbError != nil {
		// 0 rows means another tx already advanced the payment past
		// from_status. Caller has just read the payment, so a true
		// "not found" here is highly unlikely.
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrInvalidStatusTransition
		}
		return nil, dbError
	}
	return r.mapper.ToUpdatePaymentStatusByIdResult(res), nil
}

func (r *repository) UpdatePaymentVnpayFieldsByOrderId(ctx context.Context, params *dto.UpdatePaymentVnpayFieldsByOrderIdParams) (*dto.UpdatePaymentVnpayFieldsByOrderIdResult, error) {
	res, err := r.querier.UpdatePaymentVnpayFieldsByOrderId(ctx, r.mapper.ToUpdatePaymentVnpayFieldsByOrderIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrInvalidStatusTransition
		}
		return nil, dbError
	}
	return r.mapper.ToUpdatePaymentVnpayFieldsByOrderIdResult(res), nil
}

func (r *repository) SoftDeletePaymentById(ctx context.Context, params *dto.SoftDeletePaymentByIdParams) (*dto.SoftDeletePaymentByIdResult, error) {
	res, err := r.querier.SoftDeletePaymentById(ctx, r.mapper.ToSoftDeletePaymentByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrPaymentNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToSoftDeletePaymentByIdResult(res), nil
}

func (r *repository) RestorePaymentById(ctx context.Context, params *dto.RestorePaymentByIdParams) (*dto.RestorePaymentByIdResult, error) {
	res, err := r.querier.RestorePaymentById(ctx, r.mapper.ToRestorePaymentByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrPaymentNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToRestorePaymentByIdResult(res), nil
}

func (r *repository) GetPaymentByTxnRef(ctx context.Context, params *dto.GetPaymentByTxnRefParams) (*dto.GetPaymentByTxnRefResult, error) {
	res, err := r.querier.GetPaymentByTxnRef(ctx, r.mapper.ToGetPaymentByTxnRefParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrPaymentNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToGetPaymentByTxnRefResult(res), nil
}

func (r *repository) SetPaymentTxnRefAndExpiry(ctx context.Context, params *dto.SetPaymentTxnRefAndExpiryParams) (*dto.SetPaymentTxnRefAndExpiryResult, error) {
	res, err := r.querier.SetPaymentTxnRefAndExpiry(ctx, r.mapper.ToSetPaymentTxnRefAndExpiryParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrPaymentNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToSetPaymentTxnRefAndExpiryResult(res), nil
}

func (r *repository) InsertVnpayIpnLog(ctx context.Context, params *dto.InsertVnpayIpnLogParams) (*dto.InsertVnpayIpnLogResult, error) {
	res, err := r.querier.InsertVnpayIpnLog(ctx, r.mapper.ToInsertVnpayIpnLogParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToInsertVnpayIpnLogResult(res), nil
}
