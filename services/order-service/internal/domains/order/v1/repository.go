package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/order-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/order-service/internal/domains/order/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/db"
)

type Repository interface {
	CreateOrder(context.Context, *dto.CreateOrderParams) (*dto.CreateOrderResult, error)
	CreateOrderItem(context.Context, *dto.CreateOrderItemParams) (*dto.CreateOrderItemResult, error)
	CreateOrderRelation(context.Context, *dto.CreateOrderRelationParams) (*dto.CreateOrderRelationResult, error)
	GetOrderById(context.Context, *dto.GetOrderByIdParams) (*dto.GetOrderByIdResult, error)
	GetOrderByIdAndUserId(context.Context, *dto.GetOrderByIdAndUserIdParams) (*dto.GetOrderByIdAndUserIdResult, error)
	GetOrderItemsByOrderId(context.Context, *dto.GetOrderItemsByOrderIdParams) ([]*dto.GetOrderItemsByOrderIdResult, error)
	GetOrderRelationsByOrderId(context.Context, *dto.GetOrderRelationsByOrderIdParams) ([]*dto.GetOrderRelationsByOrderIdResult, error)
	CountOrderRelationsByOrderId(context.Context, *dto.CountOrderRelationsByOrderIdParams) (int64, error)
	ListMyOrders(context.Context, *dto.ListMyOrdersParams) ([]*dto.ListMyOrdersResult, error)
	CountMyOrders(context.Context, *dto.CountMyOrdersParams) (int64, error)
	ListOrders(context.Context, *dto.ListOrdersParams) ([]*dto.ListOrdersResult, error)
	CountOrders(context.Context, *dto.CountOrdersParams) (int64, error)
	UpdateOrderStatusById(context.Context, *dto.UpdateOrderStatusByIdParams) (*dto.UpdateOrderStatusByIdResult, error)
	SoftDeleteOrderById(context.Context, *dto.SoftDeleteOrderByIdParams) (*dto.SoftDeleteOrderByIdResult, error)
	RestoreOrderById(context.Context, *dto.RestoreOrderByIdParams) (*dto.RestoreOrderByIdResult, error)
	GetOrderByIdempotencyKey(context.Context, *dto.GetOrderByIdempotencyKeyParams) (*dto.GetOrderByIdResult, error)
	SetOrderIdempotencyAndExpiry(context.Context, *dto.SetOrderIdempotencyAndExpiryParams) error
	CreateOrderStatusHistory(context.Context, *dto.CreateOrderStatusHistoryParams) error
	ListOrdersStuckPendingWithPaidPayment(context.Context, *dto.ListOrdersStuckPendingWithPaidPaymentParams) ([]*dto.ListOrdersStuckPendingWithPaidPaymentResult, error)
	ListPendingOrdersExpiredBefore(context.Context, *dto.ListPendingOrdersExpiredBeforeParams) ([]*dto.ListPendingOrdersExpiredBeforeResult, error)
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

func (r *repository) CreateOrder(ctx context.Context, params *dto.CreateOrderParams) (*dto.CreateOrderResult, error) {
	res, err := r.querier.CreateOrder(ctx, r.mapper.ToCreateOrderParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToCreateOrderResult(res), nil
}

func (r *repository) CreateOrderItem(ctx context.Context, params *dto.CreateOrderItemParams) (*dto.CreateOrderItemResult, error) {
	res, err := r.querier.CreateOrderItem(ctx, r.mapper.ToCreateOrderItemParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToCreateOrderItemResult(res), nil
}

func (r *repository) CreateOrderRelation(ctx context.Context, params *dto.CreateOrderRelationParams) (*dto.CreateOrderRelationResult, error) {
	res, err := r.querier.CreateOrderRelation(ctx, r.mapper.ToCreateOrderRelationParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToCreateOrderRelationResult(res), nil
}

func (r *repository) GetOrderById(ctx context.Context, params *dto.GetOrderByIdParams) (*dto.GetOrderByIdResult, error) {
	res, err := r.querier.GetOrderById(ctx, r.mapper.ToGetOrderByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToGetOrderByIdResult(res), nil
}

func (r *repository) GetOrderByIdAndUserId(ctx context.Context, params *dto.GetOrderByIdAndUserIdParams) (*dto.GetOrderByIdAndUserIdResult, error) {
	res, err := r.querier.GetOrderByIdAndUserId(ctx, r.mapper.ToGetOrderByIdAndUserIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToGetOrderByIdAndUserIdResult(res), nil
}

func (r *repository) GetOrderItemsByOrderId(ctx context.Context, params *dto.GetOrderItemsByOrderIdParams) ([]*dto.GetOrderItemsByOrderIdResult, error) {
	rows, err := r.querier.GetOrderItemsByOrderId(ctx, r.mapper.ToGetOrderItemsByOrderIdParams(params))
	return r.mapper.ToGetOrderItemsByOrderIdResult(rows), db.HandleDBError(err)
}

func (r *repository) GetOrderRelationsByOrderId(ctx context.Context, params *dto.GetOrderRelationsByOrderIdParams) ([]*dto.GetOrderRelationsByOrderIdResult, error) {
	rows, err := r.querier.GetOrderRelationsByOrderId(ctx, r.mapper.ToGetOrderRelationsByOrderIdParams(params))
	return r.mapper.ToGetOrderRelationsByOrderIdResult(rows), db.HandleDBError(err)
}

func (r *repository) CountOrderRelationsByOrderId(ctx context.Context, params *dto.CountOrderRelationsByOrderIdParams) (int64, error) {
	res, err := r.querier.CountOrderRelationsByOrderId(ctx, r.mapper.ToCountOrderRelationsByOrderIdParams(params))
	return res, db.HandleDBError(err)
}

func (r *repository) ListMyOrders(ctx context.Context, params *dto.ListMyOrdersParams) ([]*dto.ListMyOrdersResult, error) {
	rows, err := r.querier.ListMyOrders(ctx, r.mapper.ToListMyOrdersParams(params))
	return r.mapper.ToListMyOrdersResult(rows), db.HandleDBError(err)
}

func (r *repository) CountMyOrders(ctx context.Context, params *dto.CountMyOrdersParams) (int64, error) {
	res, err := r.querier.CountMyOrders(ctx, r.mapper.ToCountMyOrdersParams(params))
	return res, db.HandleDBError(err)
}

func (r *repository) ListOrders(ctx context.Context, params *dto.ListOrdersParams) ([]*dto.ListOrdersResult, error) {
	rows, err := r.querier.ListOrders(ctx, r.mapper.ToListOrdersParams(params))
	return r.mapper.ToListOrdersResult(rows), db.HandleDBError(err)
}

func (r *repository) CountOrders(ctx context.Context, params *dto.CountOrdersParams) (int64, error) {
	res, err := r.querier.CountOrders(ctx, r.mapper.ToCountOrdersParams(params))
	return res, db.HandleDBError(err)
}

func (r *repository) UpdateOrderStatusById(ctx context.Context, params *dto.UpdateOrderStatusByIdParams) (*dto.UpdateOrderStatusByIdResult, error) {
	res, err := r.querier.UpdateOrderStatusById(ctx, r.mapper.ToUpdateOrderStatusByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		// 0 rows here means EITHER the order doesn't exist OR another
		// transaction transitioned it away from from_status. In both
		// callers (CancelOrder, UpdateOrderStatus, VnpayIpn), the row is
		// known to exist from a prior GetOrderById within the same tx, so
		// in practice this signals a concurrent transition.
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrInvalidStatusTransition
		}
		return nil, dbError
	}
	return r.mapper.ToUpdateOrderStatusByIdResult(res), nil
}

func (r *repository) SoftDeleteOrderById(ctx context.Context, params *dto.SoftDeleteOrderByIdParams) (*dto.SoftDeleteOrderByIdResult, error) {
	res, err := r.querier.SoftDeleteOrderById(ctx, r.mapper.ToSoftDeleteOrderByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToSoftDeleteOrderByIdResult(res), nil
}

func (r *repository) RestoreOrderById(ctx context.Context, params *dto.RestoreOrderByIdParams) (*dto.RestoreOrderByIdResult, error) {
	res, err := r.querier.RestoreOrderById(ctx, r.mapper.ToRestoreOrderByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToRestoreOrderByIdResult(res), nil
}

func (r *repository) GetOrderByIdempotencyKey(ctx context.Context, params *dto.GetOrderByIdempotencyKeyParams) (*dto.GetOrderByIdResult, error) {
	res, err := r.querier.GetOrderByIdempotencyKey(ctx, r.mapper.ToGetOrderByIdempotencyKeyParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToGetOrderByIdResultFromIdempotency(res), nil
}

func (r *repository) SetOrderIdempotencyAndExpiry(ctx context.Context, params *dto.SetOrderIdempotencyAndExpiryParams) error {
	err := r.querier.SetOrderIdempotencyAndExpiry(ctx, r.mapper.ToSetOrderIdempotencyAndExpiryParams(params))
	return db.HandleDBError(err)
}

func (r *repository) CreateOrderStatusHistory(ctx context.Context, params *dto.CreateOrderStatusHistoryParams) error {
	err := r.querier.CreateOrderStatusHistory(ctx, r.mapper.ToCreateOrderStatusHistoryParams(params))
	return db.HandleDBError(err)
}

func (r *repository) ListOrdersStuckPendingWithPaidPayment(ctx context.Context, params *dto.ListOrdersStuckPendingWithPaidPaymentParams) ([]*dto.ListOrdersStuckPendingWithPaidPaymentResult, error) {
	rows, err := r.querier.ListOrdersStuckPendingWithPaidPayment(ctx, r.mapper.ToListOrdersStuckPendingWithPaidPaymentParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToListOrdersStuckPendingWithPaidPaymentResult(rows), nil
}

func (r *repository) ListPendingOrdersExpiredBefore(ctx context.Context, params *dto.ListPendingOrdersExpiredBeforeParams) ([]*dto.ListPendingOrdersExpiredBeforeResult, error) {
	rows, err := r.querier.ListPendingOrdersExpiredBefore(ctx, r.mapper.ToListPendingOrdersExpiredBeforeParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToListPendingOrdersExpiredBeforeResult(rows), nil
}
