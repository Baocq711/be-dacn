package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/order-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/db"
)

type Repository interface {
	CreateShipment(context.Context, *dto.CreateShipmentParams) (*dto.CreateShipmentResult, error)
	GetShipmentById(context.Context, *dto.GetShipmentByIdParams) (*dto.ShipmentResponse, error)
	GetShipmentByOrderId(context.Context, *dto.GetShipmentByOrderIdParams) (*dto.ShipmentResponse, error)
	GetShipmentByTrackingNumber(context.Context, *dto.GetShipmentByTrackingNumberParams) (*dto.ShipmentResponse, error)
	ListShipments(context.Context, *dto.ListShipmentsParams) ([]*dto.ShipmentResponse, error)
	CountShipments(context.Context, *dto.CountShipmentsParams) (int64, error)
	UpdateShipmentStatusById(context.Context, *dto.UpdateShipmentStatusByIdParams) (*dto.ShipmentResponse, error)
	UpdateTrackingInfoById(context.Context, *dto.UpdateTrackingInfoByIdParams) (*dto.ShipmentResponse, error)
	SoftDeleteShipmentById(context.Context, *dto.SoftDeleteShipmentByIdParams) (*dto.ShipmentResponse, error)
	RestoreShipmentById(context.Context, *dto.RestoreShipmentByIdParams) (*dto.ShipmentResponse, error)
}

type repository struct {
	q      sqlc.Querier
	mapper dto.RepositoryMapper
}

func NewRepository(q sqlc.Querier, mapper dto.RepositoryMapper) Repository {
	return &repository{q: q, mapper: mapper}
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

func (r *repository) GetShipmentById(ctx context.Context, params *dto.GetShipmentByIdParams) (*dto.ShipmentResponse, error) {
	res, err := r.q.GetShipmentById(ctx, &sqlc.GetShipmentByIdParams{
		ShipmentId:     params.ShipmentId,
		IncludeDeleted: params.IncludeDeleted,
	})
	if dbError := mapShipmentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return shipmentResponseFromGetShipmentByIdResult(r.mapper.ToGetShipmentByIdResult(res)), nil
}

func (r *repository) GetShipmentByOrderId(ctx context.Context, params *dto.GetShipmentByOrderIdParams) (*dto.ShipmentResponse, error) {
	res, err := r.q.GetShipmentByOrderId(ctx, &sqlc.GetShipmentByOrderIdParams{
		OrderId:        params.OrderId,
		IncludeDeleted: params.IncludeDeleted,
	})
	if dbError := mapShipmentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return shipmentResponseFromGetShipmentByOrderIdResult(r.mapper.ToGetShipmentByOrderIdResult(res)), nil
}

func (r *repository) GetShipmentByTrackingNumber(ctx context.Context, params *dto.GetShipmentByTrackingNumberParams) (*dto.ShipmentResponse, error) {
	res, err := r.q.GetShipmentByTrackingNumber(ctx, &sqlc.GetShipmentByTrackingNumberParams{
		TrackingNumber: params.TrackingNumber,
		IncludeDeleted: params.IncludeDeleted,
	})
	if dbError := mapShipmentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return shipmentResponseFromGetShipmentByTrackingNumberResult(r.mapper.ToGetShipmentByTrackingNumberResult(res)), nil
}

func (r *repository) ListShipments(ctx context.Context, params *dto.ListShipmentsParams) ([]*dto.ShipmentResponse, error) {
	rows, err := r.q.ListShipments(ctx, &sqlc.ListShipmentsParams{
		IncludeDeleted: params.IncludeDeleted,
		OrderId:        params.OrderId,
		Status:         params.Status,
		Carrier:        params.Carrier,
		OrderBy:        params.OrderBy,
		Order:          params.Order,
		Offset:         params.Offset,
		Limit:          params.Limit,
	})
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}
	return shipmentResponsesFromListShipmentsResults(mapListShipmentResults(r.mapper, rows)), nil
}

func (r *repository) CountShipments(ctx context.Context, params *dto.CountShipmentsParams) (int64, error) {
	res, err := r.q.CountShipments(ctx, &sqlc.CountShipmentsParams{
		IncludeDeleted: params.IncludeDeleted,
		OrderId:        params.OrderId,
		Status:         params.Status,
		Carrier:        params.Carrier,
	})
	return res, db.HandleDBError(err)
}

func (r *repository) UpdateShipmentStatusById(ctx context.Context, params *dto.UpdateShipmentStatusByIdParams) (*dto.ShipmentResponse, error) {
	res, err := r.q.UpdateShipmentStatusById(ctx, &sqlc.UpdateShipmentStatusByIdParams{
		Status:         params.Status,
		Carrier:        params.Carrier,
		TrackingNumber: params.TrackingNumber,
		ShipmentId:     params.ShipmentId,
	})
	if dbError := mapShipmentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return shipmentResponseFromUpdateShipmentStatusByIdResult(r.mapper.ToUpdateShipmentStatusByIdResult(res)), nil
}

func (r *repository) UpdateTrackingInfoById(ctx context.Context, params *dto.UpdateTrackingInfoByIdParams) (*dto.ShipmentResponse, error) {
	res, err := r.q.UpdateTrackingInfoById(ctx, &sqlc.UpdateTrackingInfoByIdParams{
		Carrier:        params.Carrier,
		TrackingNumber: params.TrackingNumber,
		ShipmentId:     params.ShipmentId,
	})
	if dbError := mapShipmentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return shipmentResponseFromUpdateTrackingInfoByIdResult(r.mapper.ToUpdateTrackingInfoByIdResult(res)), nil
}

func (r *repository) SoftDeleteShipmentById(ctx context.Context, params *dto.SoftDeleteShipmentByIdParams) (*dto.ShipmentResponse, error) {
	res, err := r.q.SoftDeleteShipmentById(ctx, &sqlc.SoftDeleteShipmentByIdParams{ShipmentId: params.ShipmentId})
	if dbError := mapShipmentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return shipmentResponseFromSoftDeleteShipmentByIdResult(r.mapper.ToSoftDeleteShipmentByIdResult(res)), nil
}

func (r *repository) RestoreShipmentById(ctx context.Context, params *dto.RestoreShipmentByIdParams) (*dto.ShipmentResponse, error) {
	res, err := r.q.RestoreShipmentById(ctx, &sqlc.RestoreShipmentByIdParams{ShipmentId: params.ShipmentId})
	if dbError := mapShipmentNotFound(err); dbError != nil {
		return nil, dbError
	}
	return shipmentResponseFromRestoreShipmentByIdResult(r.mapper.ToRestoreShipmentByIdResult(res)), nil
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

func mapListShipmentResults(mapper dto.RepositoryMapper, rows []*sqlc.ListShipmentsRow) []*dto.ListShipmentsResult {
	results := make([]*dto.ListShipmentsResult, 0, len(rows))
	for _, row := range rows {
		results = append(results, mapper.ToListShipmentsResult(row))
	}
	return results
}
