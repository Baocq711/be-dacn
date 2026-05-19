package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/order-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/db"
)

type Repository interface {
	CountShipments(context.Context, *dto.CountShipmentsParams) (int64, error)
	CreateShipment(context.Context, *dto.CreateShipmentParams) (*dto.CreateShipmentResult, error)
	GetShipmentById(context.Context, *dto.GetShipmentByIdParams) (*dto.GetShipmentByIdResult, error)
	GetShipmentByOrderId(context.Context, *dto.GetShipmentByOrderIdParams) (*dto.GetShipmentByOrderIdResult, error)
	GetShipmentByTrackingNumber(context.Context, *dto.GetShipmentByTrackingNumberParams) (*dto.GetShipmentByTrackingNumberResult, error)
	ListShipments(context.Context, *dto.ListShipmentsParams) ([]*dto.ListShipmentsResult, error)
	RestoreShipmentById(context.Context, *dto.RestoreShipmentByIdParams) (*dto.RestoreShipmentByIdResult, error)
	SoftDeleteShipmentById(context.Context, *dto.SoftDeleteShipmentByIdParams) (*dto.SoftDeleteShipmentByIdResult, error)
	UpdateShipmentStatusById(context.Context, *dto.UpdateShipmentStatusByIdParams) (*dto.UpdateShipmentStatusByIdResult, error)
	UpdateTrackingInfoById(context.Context, *dto.UpdateTrackingInfoByIdParams) (*dto.UpdateTrackingInfoByIdResult, error)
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

func (r *repository) CreateShipment(ctx context.Context, params *dto.CreateShipmentParams) (*dto.CreateShipmentResult, error) {
	res, err := r.querier.CreateShipment(ctx, &sqlc.CreateShipmentParams{
		OrderId: params.OrderId,
		Status:  params.Status,
	})
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToCreateShipmentResult(res), nil
}

func (r *repository) GetShipmentById(ctx context.Context, params *dto.GetShipmentByIdParams) (*dto.GetShipmentByIdResult, error) {
	res, err := r.querier.GetShipmentById(ctx, r.mapper.ToGetShipmentByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrShipmentNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToGetShipmentByIdResult(res), nil
}

func (r *repository) GetShipmentByOrderId(ctx context.Context, params *dto.GetShipmentByOrderIdParams) (*dto.GetShipmentByOrderIdResult, error) {
	res, err := r.querier.GetShipmentByOrderId(ctx, r.mapper.ToGetShipmentByOrderIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrShipmentNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToGetShipmentByOrderIdResult(res), nil
}

func (r *repository) GetShipmentByTrackingNumber(ctx context.Context, params *dto.GetShipmentByTrackingNumberParams) (*dto.GetShipmentByTrackingNumberResult, error) {
	res, err := r.querier.GetShipmentByTrackingNumber(ctx, r.mapper.ToGetShipmentByTrackingNumberParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrShipmentNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToGetShipmentByTrackingNumberResult(res), nil
}

func (r *repository) ListShipments(ctx context.Context, params *dto.ListShipmentsParams) ([]*dto.ListShipmentsResult, error) {
	rows, err := r.querier.ListShipments(ctx, r.mapper.ToListShipmentsParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToListShipmentsResult(rows), nil
}

func (r *repository) CountShipments(ctx context.Context, params *dto.CountShipmentsParams) (int64, error) {
	res, err := r.querier.CountShipments(ctx, r.mapper.ToCountShipmentsParams(params))
	return res, db.HandleDBError(err)
}

func (r *repository) UpdateShipmentStatusById(ctx context.Context, params *dto.UpdateShipmentStatusByIdParams) (*dto.UpdateShipmentStatusByIdResult, error) {
	res, err := r.querier.UpdateShipmentStatusById(ctx, r.mapper.ToUpdateShipmentStatusByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		// 0 rows means concurrent update raced us past from_status.
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrInvalidStatusTransition
		}
		return nil, dbError
	}
	return r.mapper.ToUpdateShipmentStatusByIdResult(res), nil
}

func (r *repository) UpdateTrackingInfoById(ctx context.Context, params *dto.UpdateTrackingInfoByIdParams) (*dto.UpdateTrackingInfoByIdResult, error) {
	res, err := r.querier.UpdateTrackingInfoById(ctx, r.mapper.ToUpdateTrackingInfoByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrShipmentNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToUpdateTrackingInfoByIdResult(res), nil
}

func (r *repository) SoftDeleteShipmentById(ctx context.Context, params *dto.SoftDeleteShipmentByIdParams) (*dto.SoftDeleteShipmentByIdResult, error) {
	res, err := r.querier.SoftDeleteShipmentById(ctx, r.mapper.ToSoftDeleteShipmentByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrShipmentNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToSoftDeleteShipmentByIdResult(res), nil
}

func (r *repository) RestoreShipmentById(ctx context.Context, params *dto.RestoreShipmentByIdParams) (*dto.RestoreShipmentByIdResult, error) {
	res, err := r.querier.RestoreShipmentById(ctx, r.mapper.ToRestoreShipmentByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrShipmentNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToRestoreShipmentByIdResult(res), nil
}
