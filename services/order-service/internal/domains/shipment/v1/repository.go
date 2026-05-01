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
	q      sqlc.Querier
	mapper dto.RepositoryMapper
}

func NewRepository(q sqlc.Querier, mapper dto.RepositoryMapper) Repository {
	return &repository{
		q:      q,
		mapper: mapper,
	}
}

func (r *repository) CreateShipment(ctx context.Context, params *dto.CreateShipmentParams) (*dto.CreateShipmentResult, error) {
	res, err := r.q.CreateShipment(ctx, &sqlc.CreateShipmentParams{
		OrderId: params.OrderId,
		Status:  params.Status,
	})
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToCreateShipmentResult(res), nil
}

func (r *repository) GetShipmentById(ctx context.Context, params *dto.GetShipmentByIdParams) (*dto.GetShipmentByIdResult, error) {
	res, err := r.q.GetShipmentById(ctx, r.mapper.ToGetShipmentByIdParams(params))
	if dbError := mapShipmentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToGetShipmentByIdResult(res), nil
}

func (r *repository) GetShipmentByOrderId(ctx context.Context, params *dto.GetShipmentByOrderIdParams) (*dto.GetShipmentByOrderIdResult, error) {
	res, err := r.q.GetShipmentByOrderId(ctx, r.mapper.ToGetShipmentByOrderIdParams(params))
	if dbError := mapShipmentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToGetShipmentByOrderIdResult(res), nil
}

func (r *repository) GetShipmentByTrackingNumber(ctx context.Context, params *dto.GetShipmentByTrackingNumberParams) (*dto.GetShipmentByTrackingNumberResult, error) {
	res, err := r.q.GetShipmentByTrackingNumber(ctx, r.mapper.ToGetShipmentByTrackingNumberParams(params))
	if dbError := mapShipmentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToGetShipmentByTrackingNumberResult(res), nil
}

func (r *repository) ListShipments(ctx context.Context, params *dto.ListShipmentsParams) ([]*dto.ListShipmentsResult, error) {
	rows, err := r.q.ListShipments(ctx, r.mapper.ToListShipmentsParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToListShipmentsResult(rows), nil
}

func (r *repository) CountShipments(ctx context.Context, params *dto.CountShipmentsParams) (int64, error) {
	res, err := r.q.CountShipments(ctx, r.mapper.ToCountShipmentsParams(params))
	return res, db.HandleDBError(err)
}

func (r *repository) UpdateShipmentStatusById(ctx context.Context, params *dto.UpdateShipmentStatusByIdParams) (*dto.UpdateShipmentStatusByIdResult, error) {
	res, err := r.q.UpdateShipmentStatusById(ctx, r.mapper.ToUpdateShipmentStatusByIdParams(params))
	if dbError := mapShipmentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToUpdateShipmentStatusByIdResult(res), nil
}

func (r *repository) UpdateTrackingInfoById(ctx context.Context, params *dto.UpdateTrackingInfoByIdParams) (*dto.UpdateTrackingInfoByIdResult, error) {
	res, err := r.q.UpdateTrackingInfoById(ctx, r.mapper.ToUpdateTrackingInfoByIdParams(params))
	if dbError := mapShipmentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToUpdateTrackingInfoByIdResult(res), nil
}

func (r *repository) SoftDeleteShipmentById(ctx context.Context, params *dto.SoftDeleteShipmentByIdParams) (*dto.SoftDeleteShipmentByIdResult, error) {
	res, err := r.q.SoftDeleteShipmentById(ctx, r.mapper.ToSoftDeleteShipmentByIdParams(params))
	if dbError := mapShipmentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToSoftDeleteShipmentByIdResult(res), nil
}

func (r *repository) RestoreShipmentById(ctx context.Context, params *dto.RestoreShipmentByIdParams) (*dto.RestoreShipmentByIdResult, error) {
	res, err := r.q.RestoreShipmentById(ctx, r.mapper.ToRestoreShipmentByIdParams(params))
	if dbError := mapShipmentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToRestoreShipmentByIdResult(res), nil
}

func mapShipmentNotFound(err error) error {
	dbError := db.HandleDBError(err)
	if dbError == nil {
		return nil
	}
	if errors.Is(dbError, db.ErrNotFound) {
		return ErrShipmentNotFound
	}
	return dbError
}
