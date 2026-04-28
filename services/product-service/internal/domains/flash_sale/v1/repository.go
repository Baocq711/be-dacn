package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/product-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/product-service/internal/domains/flash_sale/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/db"
	"github.com/google/uuid"
)

type Repository interface {
	CreateFlashSale(context.Context, *dto.CreateFlashSaleParams) (*dto.CreateFlashSaleResult, error)
	GetFlashSaleById(context.Context, *dto.GetFlashSaleByIdParams) (*dto.GetFlashSaleByIdResult, error)
	ListFlashSales(context.Context, *dto.ListFlashSalesParams) ([]*dto.ListFlashSalesResult, error)
	CountFlashSales(context.Context, *dto.CountFlashSalesParams) (int64, error)
	UpdateFlashSale(context.Context, *dto.UpdateFlashSaleParams) (*dto.UpdateFlashSaleResult, error)
	DeleteFlashSale(context.Context, *dto.DeleteFlashSaleParams) error
	GetActiveFlashSales(context.Context) ([]*dto.GetActiveFlashSalesResult, error)
	AddFlashSaleItem(context.Context, *dto.AddFlashSaleItemParams) (*dto.AddFlashSaleItemResult, error)
	RemoveFlashSaleItems(context.Context, *dto.RemoveFlashSaleItemsParams) error
	ListFlashSaleItemsByFlashSaleId(context.Context, *dto.ListFlashSaleItemsByFlashSaleIdParams) ([]*dto.ListFlashSaleItemsByFlashSaleIdResult, error)
	GetFlashSalePricesByVariantIds(context.Context, []uuid.UUID) ([]*dto.GetFlashSalePricesByVariantIdsResult, error)
	IncrementFlashSaleItemSoldCount(context.Context, *dto.IncrementFlashSaleItemSoldCountParams) (int64, error)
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

func (r *repository) CreateFlashSale(ctx context.Context, params *dto.CreateFlashSaleParams) (*dto.CreateFlashSaleResult, error) {
	res, err := r.q.CreateFlashSale(ctx, r.mapper.ToCreateFlashSaleParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	return r.mapper.ToCreateFlashSaleResult(res), nil
}

func (r *repository) GetFlashSaleById(ctx context.Context, params *dto.GetFlashSaleByIdParams) (*dto.GetFlashSaleByIdResult, error) {
	res, err := r.q.GetFlashSaleById(ctx, r.mapper.ToGetFlashSaleByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrFlashSaleNotFound
		}
		return nil, dbError
	}

	return r.mapper.ToGetFlashSaleByIdResult(res), nil
}

func (r *repository) ListFlashSales(ctx context.Context, params *dto.ListFlashSalesParams) ([]*dto.ListFlashSalesResult, error) {
	res, err := r.q.ListFlashSales(ctx, r.mapper.ToListFlashSalesParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	results := r.mapper.ToListFlashSalesResult(res)
	if results == nil {
		return []*dto.ListFlashSalesResult{}, nil
	}

	return results, nil
}

func (r *repository) CountFlashSales(ctx context.Context, params *dto.CountFlashSalesParams) (int64, error) {
	res, err := r.q.CountFlashSales(ctx, r.mapper.ToCountFlashSalesParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return 0, dbError
	}

	return res, nil
}

func (r *repository) UpdateFlashSale(ctx context.Context, params *dto.UpdateFlashSaleParams) (*dto.UpdateFlashSaleResult, error) {
	res, err := r.q.UpdateFlashSale(ctx, r.mapper.ToUpdateFlashSaleParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrFlashSaleNotFound
		}
		return nil, dbError
	}

	return r.mapper.ToUpdateFlashSaleResult(res), nil
}

func (r *repository) DeleteFlashSale(ctx context.Context, params *dto.DeleteFlashSaleParams) error {
	_, err := r.q.GetFlashSaleById(ctx, r.mapper.ToGetFlashSaleByIdParams(&dto.GetFlashSaleByIdParams{
		FlashSaleId: params.FlashSaleId,
	}))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return ErrFlashSaleNotFound
		}
		return dbError
	}

	return db.HandleDBError(r.q.DeleteFlashSale(ctx, r.mapper.ToDeleteFlashSaleParams(params)))
}

func (r *repository) GetActiveFlashSales(ctx context.Context) ([]*dto.GetActiveFlashSalesResult, error) {
	res, err := r.q.GetActiveFlashSales(ctx)
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	results := r.mapper.ToGetActiveFlashSalesResult(res)
	if results == nil {
		return []*dto.GetActiveFlashSalesResult{}, nil
	}

	return results, nil
}

func (r *repository) AddFlashSaleItem(ctx context.Context, params *dto.AddFlashSaleItemParams) (*dto.AddFlashSaleItemResult, error) {
	res, err := r.q.AddFlashSaleItem(ctx, r.mapper.ToAddFlashSaleItemParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	return r.mapper.ToAddFlashSaleItemResult(res), nil
}

func (r *repository) RemoveFlashSaleItems(ctx context.Context, params *dto.RemoveFlashSaleItemsParams) error {
	return db.HandleDBError(r.q.RemoveFlashSaleItems(ctx, r.mapper.ToRemoveFlashSaleItemsParams(params)))
}

func (r *repository) ListFlashSaleItemsByFlashSaleId(ctx context.Context, params *dto.ListFlashSaleItemsByFlashSaleIdParams) ([]*dto.ListFlashSaleItemsByFlashSaleIdResult, error) {
	res, err := r.q.ListFlashSaleItemsByFlashSaleId(ctx, r.mapper.ToListFlashSaleItemsByFlashSaleIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	results := r.mapper.ToListFlashSaleItemsByFlashSaleIdResult(res)
	if results == nil {
		return []*dto.ListFlashSaleItemsByFlashSaleIdResult{}, nil
	}

	return results, nil
}

func (r *repository) GetFlashSalePricesByVariantIds(ctx context.Context, variantIds []uuid.UUID) ([]*dto.GetFlashSalePricesByVariantIdsResult, error) {
	res, err := r.q.GetFlashSalePricesByVariantIds(ctx, r.mapper.ToGetFlashSalePricesByVariantIdsParams(&dto.GetFlashSalePricesByVariantIdsParams{
		VariantIds: variantIds,
	}))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	results := r.mapper.ToGetFlashSalePricesByVariantIdsResult(res)
	if results == nil {
		return []*dto.GetFlashSalePricesByVariantIdsResult{}, nil
	}

	return results, nil
}

func (r *repository) IncrementFlashSaleItemSoldCount(ctx context.Context, params *dto.IncrementFlashSaleItemSoldCountParams) (int64, error) {
	res, err := r.q.IncrementFlashSaleItemSoldCount(ctx, r.mapper.ToIncrementFlashSaleItemSoldCountParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return 0, dbError
	}

	return res, nil
}
