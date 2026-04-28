package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/product-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/product-service/internal/domains/bulk_discount/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/db"
)

type Repository interface {
	CreateBulkDiscountTier(context.Context, *dto.CreateBulkDiscountTierParams) (*dto.CreateBulkDiscountTierResult, error)
	GetBulkDiscountTierById(context.Context, *dto.GetBulkDiscountTierByIdParams) (*dto.GetBulkDiscountTierByIdResult, error)
	ListBulkDiscountTiers(context.Context, *dto.ListBulkDiscountTiersParams) ([]*dto.ListBulkDiscountTiersResult, error)
	CountBulkDiscountTiers(context.Context, *dto.CountBulkDiscountTiersParams) (int64, error)
	UpdateBulkDiscountTier(context.Context, *dto.UpdateBulkDiscountTierParams) (*dto.UpdateBulkDiscountTierResult, error)
	DeleteBulkDiscountTier(context.Context, *dto.DeleteBulkDiscountTierParams) error
	GetBulkDiscountTiersForProduct(context.Context, *dto.GetBulkDiscountTiersForProductParams) ([]*dto.GetBulkDiscountTiersForProductResult, error)
	GetBestBulkDiscountForProduct(context.Context, *dto.GetBestBulkDiscountForProductParams) (*dto.GetBestBulkDiscountForProductResult, error)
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

func (r *repository) CreateBulkDiscountTier(ctx context.Context, params *dto.CreateBulkDiscountTierParams) (*dto.CreateBulkDiscountTierResult, error) {
	res, err := r.q.CreateBulkDiscountTier(ctx, r.mapper.ToCreateBulkDiscountTierParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	return r.mapper.ToCreateBulkDiscountTierResult(res), nil
}

func (r *repository) GetBulkDiscountTierById(ctx context.Context, params *dto.GetBulkDiscountTierByIdParams) (*dto.GetBulkDiscountTierByIdResult, error) {
	res, err := r.q.GetBulkDiscountTierById(ctx, r.mapper.ToGetBulkDiscountTierByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrBulkDiscountTierNotFound
		}
		return nil, dbError
	}

	return r.mapper.ToGetBulkDiscountTierByIdResult(res), nil
}

func (r *repository) ListBulkDiscountTiers(ctx context.Context, params *dto.ListBulkDiscountTiersParams) ([]*dto.ListBulkDiscountTiersResult, error) {
	res, err := r.q.ListBulkDiscountTiers(ctx, r.mapper.ToListBulkDiscountTiersParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	results := r.mapper.ToListBulkDiscountTiersResult(res)
	if results == nil {
		return []*dto.ListBulkDiscountTiersResult{}, nil
	}

	return results, nil
}

func (r *repository) CountBulkDiscountTiers(ctx context.Context, params *dto.CountBulkDiscountTiersParams) (int64, error) {
	res, err := r.q.CountBulkDiscountTiers(ctx, r.mapper.ToCountBulkDiscountTiersParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return 0, dbError
	}

	return res, nil
}

func (r *repository) UpdateBulkDiscountTier(ctx context.Context, params *dto.UpdateBulkDiscountTierParams) (*dto.UpdateBulkDiscountTierResult, error) {
	res, err := r.q.UpdateBulkDiscountTier(ctx, r.mapper.ToUpdateBulkDiscountTierParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrBulkDiscountTierNotFound
		}
		return nil, dbError
	}

	return r.mapper.ToUpdateBulkDiscountTierResult(res), nil
}

func (r *repository) DeleteBulkDiscountTier(ctx context.Context, params *dto.DeleteBulkDiscountTierParams) error {
	_, err := r.q.GetBulkDiscountTierById(ctx, r.mapper.ToGetBulkDiscountTierByIdParams(&dto.GetBulkDiscountTierByIdParams{
		BulkDiscountTierId: params.BulkDiscountTierId,
	}))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return ErrBulkDiscountTierNotFound
		}
		return dbError
	}

	return db.HandleDBError(r.q.DeleteBulkDiscountTier(ctx, r.mapper.ToDeleteBulkDiscountTierParams(params)))
}

func (r *repository) GetBulkDiscountTiersForProduct(ctx context.Context, params *dto.GetBulkDiscountTiersForProductParams) ([]*dto.GetBulkDiscountTiersForProductResult, error) {
	res, err := r.q.GetBulkDiscountTiersForProduct(ctx, r.mapper.ToGetBulkDiscountTiersForProductParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	results := r.mapper.ToGetBulkDiscountTiersForProductResult(res)
	if results == nil {
		return []*dto.GetBulkDiscountTiersForProductResult{}, nil
	}

	return results, nil
}

func (r *repository) GetBestBulkDiscountForProduct(ctx context.Context, params *dto.GetBestBulkDiscountForProductParams) (*dto.GetBestBulkDiscountForProductResult, error) {
	res, err := r.q.GetBestBulkDiscountForProduct(ctx, r.mapper.ToGetBestBulkDiscountForProductParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, nil
		}
		return nil, dbError
	}

	return r.mapper.ToGetBestBulkDiscountForProductResult(res), nil
}
