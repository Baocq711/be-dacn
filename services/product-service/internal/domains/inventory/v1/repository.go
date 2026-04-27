package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/product-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/product-service/internal/domains/inventory/v1/dto"
	"github.com/jackc/pgx/v5"
)

type Repository interface {
	ReserveStock(context.Context, *dto.ReserveStockParams) (*dto.StockMutationResult, error)
	ReleaseStock(context.Context, *dto.ReleaseStockParams) (*dto.StockMutationResult, error)
	DeductStock(context.Context, *dto.DeductStockParams) (*dto.StockMutationResult, error)
	ReturnStock(context.Context, *dto.ReturnStockParams) (*dto.StockMutationResult, error)
	GetVariantStockInfo(context.Context, *dto.GetVariantStockInfoParams) (*dto.GetVariantStockInfoResult, error)
	UpdateVariantStock(context.Context, *dto.UpdateVariantStockParams) (*dto.UpdateVariantStockResult, error)
	SetLowStockThreshold(context.Context, *dto.SetLowStockThresholdParams) (*dto.SetLowStockThresholdResult, error)
	SetAllowPreOrder(context.Context, *dto.SetAllowPreOrderParams) (*dto.SetAllowPreOrderResult, error)
	ListLowStockVariants(context.Context, *dto.ListLowStockVariantsParams) ([]*dto.ListLowStockVariantsResult, error)
	CountLowStockVariants(context.Context) (int64, error)
	InsertStockMovement(context.Context, *dto.InsertStockMovementParams) (*dto.InsertStockMovementResult, error)
	ListStockMovementsByVariantId(context.Context, *dto.ListStockMovementsByVariantIdParams) ([]*dto.ListStockMovementsByVariantIdResult, error)
	CountStockMovementsByVariantId(context.Context, *dto.CountStockMovementsByVariantIdParams) (int64, error)
}

type repository struct {
	q      sqlc.Querier
	mapper dto.RepositoryMapper
}

func NewRepository(q sqlc.Querier) Repository {
	return &repository{q: q, mapper: &dto.RepositoryMapperImpl{}}
}

func (r *repository) ReserveStock(ctx context.Context, params *dto.ReserveStockParams) (*dto.StockMutationResult, error) {
	row, err := r.q.ReserveStock(ctx, r.mapper.ToReserveStockParams(params))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrReserveStockFailed
		}
		return nil, err
	}
	return r.mapper.ToStockMutationResult(row), nil
}

func (r *repository) ReleaseStock(ctx context.Context, params *dto.ReleaseStockParams) (*dto.StockMutationResult, error) {
	row, err := r.q.ReleaseStock(ctx, r.mapper.ToReleaseStockParams(params))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrReleaseStockFailed
		}
		return nil, err
	}
	return r.mapper.ToReleaseStockResult(row), nil
}

func (r *repository) DeductStock(ctx context.Context, params *dto.DeductStockParams) (*dto.StockMutationResult, error) {
	row, err := r.q.DeductStock(ctx, r.mapper.ToDeductStockParams(params))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrDeductStockFailed
		}
		return nil, err
	}
	return r.mapper.ToDeductStockResult(row), nil
}

func (r *repository) ReturnStock(ctx context.Context, params *dto.ReturnStockParams) (*dto.StockMutationResult, error) {
	row, err := r.q.ReturnStock(ctx, r.mapper.ToReturnStockParams(params))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrReturnStockFailed
		}
		return nil, err
	}
	return r.mapper.ToReturnStockResult(row), nil
}

func (r *repository) GetVariantStockInfo(ctx context.Context, params *dto.GetVariantStockInfoParams) (*dto.GetVariantStockInfoResult, error) {
	row, err := r.q.GetVariantStockInfo(ctx, r.mapper.ToGetVariantStockInfoParams(params))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrVariantNotFound
		}
		return nil, err
	}
	return r.mapper.ToGetVariantStockInfoResult(row), nil
}

func (r *repository) UpdateVariantStock(ctx context.Context, params *dto.UpdateVariantStockParams) (*dto.UpdateVariantStockResult, error) {
	row, err := r.q.UpdateVariantStock(ctx, r.mapper.ToUpdateVariantStockParams(params))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrVariantNotFound
		}
		return nil, err
	}
	return r.mapper.ToUpdateVariantStockResult(row), nil
}

func (r *repository) SetLowStockThreshold(ctx context.Context, params *dto.SetLowStockThresholdParams) (*dto.SetLowStockThresholdResult, error) {
	row, err := r.q.SetLowStockThreshold(ctx, r.mapper.ToSetLowStockThresholdParams(params))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrVariantNotFound
		}
		return nil, err
	}
	return r.mapper.ToSetLowStockThresholdResult(row), nil
}

func (r *repository) SetAllowPreOrder(ctx context.Context, params *dto.SetAllowPreOrderParams) (*dto.SetAllowPreOrderResult, error) {
	row, err := r.q.SetAllowPreOrder(ctx, r.mapper.ToSetAllowPreOrderParams(params))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrVariantNotFound
		}
		return nil, err
	}
	return r.mapper.ToSetAllowPreOrderResult(row), nil
}

func (r *repository) ListLowStockVariants(ctx context.Context, params *dto.ListLowStockVariantsParams) ([]*dto.ListLowStockVariantsResult, error) {
	rows, err := r.q.ListLowStockVariants(ctx, r.mapper.ToListLowStockVariantsParams(params))
	if err != nil {
		return nil, err
	}
	return r.mapper.ToListLowStockVariantsResult(rows), nil
}

func (r *repository) CountLowStockVariants(ctx context.Context) (int64, error) {
	return r.q.CountLowStockVariants(ctx)
}

func (r *repository) InsertStockMovement(ctx context.Context, params *dto.InsertStockMovementParams) (*dto.InsertStockMovementResult, error) {
	row, err := r.q.InsertStockMovement(ctx, r.mapper.ToInsertStockMovementParams(params))
	if err != nil {
		return nil, err
	}
	return r.mapper.ToInsertStockMovementResult(row), nil
}

func (r *repository) ListStockMovementsByVariantId(ctx context.Context, params *dto.ListStockMovementsByVariantIdParams) ([]*dto.ListStockMovementsByVariantIdResult, error) {
	rows, err := r.q.ListStockMovementsByVariantId(ctx, r.mapper.ToListStockMovementsByVariantIdParams(params))
	if err != nil {
		return nil, err
	}
	return r.mapper.ToListStockMovementsByVariantIdResult(rows), nil
}

func (r *repository) CountStockMovementsByVariantId(ctx context.Context, params *dto.CountStockMovementsByVariantIdParams) (int64, error) {
	return r.q.CountStockMovementsByVariantId(ctx, r.mapper.ToCountStockMovementsByVariantIdParams(params))
}
