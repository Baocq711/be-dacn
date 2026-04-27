package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/product-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/product-service/internal/domains/variant/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/db"
)

type Repository interface {
	CreateVariant(context.Context, *dto.CreateVariantParams) (*dto.CreateVariantResult, error)
	GetVariantById(context.Context, *dto.GetVariantByIdParams) (*dto.GetVariantByIdResult, error)
	GetVariantBySku(context.Context, *dto.GetVariantBySkuParams) (*dto.GetVariantBySkuResult, error)
	ListVariantsByProductId(context.Context, *dto.ListVariantsByProductIdParams) ([]*dto.ListVariantsByProductIdResult, error)
	ListVariantsByProductIds(context.Context, *dto.ListVariantsByProductIdsParams) ([]*dto.ListVariantsByProductIdsResult, error)
	CountVariantsByProductId(context.Context, *dto.CountVariantsByProductIdParams) (int64, error)
	CheckSkuExists(context.Context, *dto.CheckSkuExistsParams) (bool, error)
	CheckSkuExistsExcludeId(context.Context, *dto.CheckSkuExistsExcludeIdParams) (bool, error)
	UpdateVariant(context.Context, *dto.UpdateVariantParams) (*dto.UpdateVariantResult, error)
	DeleteVariant(context.Context, *dto.DeleteVariantParams) error
	DeleteVariantsByProductId(context.Context, *dto.DeleteVariantsByProductIdParams) error
	GetVariantsByIds(context.Context, *dto.GetVariantsByIdsParams) ([]*dto.GetVariantsByIdsResult, error)
	CreateVariantsWithBatchOne(context.Context, []*dto.CreateVariantsWithBatchOneParams) ([]*dto.CreateVariantsWithBatchOneResult, error)
	UpsertVariantsByProductIdBatchOne(context.Context, []*dto.UpsertVariantsByProductIdBatchOneParams) ([]*dto.UpsertVariantsByProductIdBatchOneResult, error)
	SoftDeleteMissingVariants(context.Context, *dto.SoftDeleteMissingVariantsParams) (int64, error)
	SoftDeleteMissingVariantsByIds(context.Context, *dto.SoftDeleteMissingVariantsByIdsParams) (int64, error)
}

type repository struct {
	q      sqlc.Querier
	mapper dto.RepositoryMapper
}

func NewRepository(q sqlc.Querier) Repository {
	return &repository{
		q:      q,
		mapper: &dto.RepositoryMapperImpl{},
	}
}

func (r *repository) CreateVariant(ctx context.Context, params *dto.CreateVariantParams) (*dto.CreateVariantResult, error) {
	res, err := r.q.CreateVariant(ctx, r.mapper.ToCreateVariantParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrUniqueViolation) {
			return nil, ErrVariantSkuAlreadyExists
		}
		return nil, dbError
	}
	return r.mapper.ToCreateVariantResult(res), nil
}

func (r *repository) GetVariantById(ctx context.Context, params *dto.GetVariantByIdParams) (*dto.GetVariantByIdResult, error) {
	res, err := r.q.GetVariantById(ctx, r.mapper.ToGetVariantByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrVariantNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToGetVariantByIdResult(res), nil
}

func (r *repository) GetVariantBySku(ctx context.Context, params *dto.GetVariantBySkuParams) (*dto.GetVariantBySkuResult, error) {
	res, err := r.q.GetVariantBySku(ctx, r.mapper.ToGetVariantBySkuParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrVariantNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToGetVariantBySkuResult(res), nil
}

func (r *repository) ListVariantsByProductId(ctx context.Context, params *dto.ListVariantsByProductIdParams) ([]*dto.ListVariantsByProductIdResult, error) {
	rows, err := r.q.ListVariantsByProductId(ctx, r.mapper.ToListVariantsByProductIdParams(params))
	return r.mapper.ToListVariantsByProductIdResult(rows), db.HandleDBError(err)
}

func (r *repository) CountVariantsByProductId(ctx context.Context, params *dto.CountVariantsByProductIdParams) (int64, error) {
	res, err := r.q.CountVariantsByProductId(ctx, r.mapper.ToCountVariantsByProductIdParams(params))
	return res, db.HandleDBError(err)
}

func (r *repository) CheckSkuExists(ctx context.Context, params *dto.CheckSkuExistsParams) (bool, error) {
	res, err := r.q.CheckSkuExists(ctx, r.mapper.ToCheckSkuExistsParams(params))
	return res, db.HandleDBError(err)
}

func (r *repository) CheckSkuExistsExcludeId(ctx context.Context, params *dto.CheckSkuExistsExcludeIdParams) (bool, error) {
	res, err := r.q.CheckSkuExistsExcludeId(ctx, r.mapper.ToCheckSkuExistsExcludeIdParams(params))
	return res, db.HandleDBError(err)
}

func (r *repository) UpdateVariant(ctx context.Context, params *dto.UpdateVariantParams) (*dto.UpdateVariantResult, error) {
	res, err := r.q.UpdateVariant(ctx, r.mapper.ToUpdateVariantParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrVariantNotFound
		}
		if errors.Is(dbError, db.ErrUniqueViolation) {
			return nil, ErrVariantSkuAlreadyExists
		}
		return nil, dbError
	}
	return r.mapper.ToUpdateVariantResult(res), nil
}

func (r *repository) DeleteVariant(ctx context.Context, params *dto.DeleteVariantParams) error {
	return db.HandleDBError(r.q.DeleteVariant(ctx, r.mapper.ToDeleteVariantParams(params)))
}

func (r *repository) DeleteVariantsByProductId(ctx context.Context, params *dto.DeleteVariantsByProductIdParams) error {
	return db.HandleDBError(r.q.DeleteVariantsByProductId(ctx, r.mapper.ToDeleteVariantsByProductIdParams(params)))
}

func (r *repository) GetVariantsByIds(ctx context.Context, params *dto.GetVariantsByIdsParams) ([]*dto.GetVariantsByIdsResult, error) {
	rows, err := r.q.GetVariantsByIds(ctx, r.mapper.ToGetVariantsByIdsParams(params))
	return r.mapper.ToGetVariantsByIdsResult(rows), db.HandleDBError(err)
}

func (r *repository) CreateVariantsWithBatchOne(ctx context.Context, params []*dto.CreateVariantsWithBatchOneParams) ([]*dto.CreateVariantsWithBatchOneResult, error) {
	batch := r.q.CreateVariantsWithBatchOne(ctx, r.mapper.ToCreateVariantsParams(params))
	var err error
	defer func(cause error) {
		if cause != nil {
			err = errors.Join(cause, err)
		}
	}(batch.Close())

	var rows []*sqlc.CreateVariantsWithBatchOneRow = make([]*sqlc.CreateVariantsWithBatchOneRow, 0, len(params))

	batch.QueryRow(func(i int, cvwbor *sqlc.CreateVariantsWithBatchOneRow, batchErr error) {
		if err != nil {
			err = errors.Join(err, batchErr)
			return
		}
		rows = append(rows, cvwbor)
	})

	return r.mapper.ToCreateVariantsResult(rows), db.HandleDBError(err)
}

func (r *repository) UpsertVariantsByProductIdBatchOne(ctx context.Context, params []*dto.UpsertVariantsByProductIdBatchOneParams) ([]*dto.UpsertVariantsByProductIdBatchOneResult, error) {
	batch := r.q.UpsertVariantsByProductIdBatchOne(ctx, r.mapper.ToUpsertVariantsByProductIdBatchOneParams(params))
	var err error
	defer func(cause error) {
		if cause != nil {
			err = errors.Join(cause, err)
		}
	}(batch.Close())

	var rows []*sqlc.UpsertVariantsByProductIdBatchOneRow = make([]*sqlc.UpsertVariantsByProductIdBatchOneRow, 0, len(params))

	batch.QueryRow(func(i int, uvbpbor *sqlc.UpsertVariantsByProductIdBatchOneRow, batchErr error) {
		if err != nil {
			err = errors.Join(err, batchErr)
			return
		}
		rows = append(rows, uvbpbor)
	})

	return r.mapper.ToUpsertVariantsByProductIdBatchOneResult(rows), db.HandleDBError(err)
}

func (r *repository) SoftDeleteMissingVariants(ctx context.Context, params *dto.SoftDeleteMissingVariantsParams) (int64, error) {
	res, err := r.q.SoftDeleteMissingVariants(ctx, r.mapper.ToSoftDeleteMissingVariantsParams(params))
	return res, db.HandleDBError(err)
}

func (r *repository) SoftDeleteMissingVariantsByIds(ctx context.Context, params *dto.SoftDeleteMissingVariantsByIdsParams) (int64, error) {
	res, err := r.q.SoftDeleteMissingVariantsByIds(ctx, r.mapper.ToSoftDeleteMissingVariantsByIdsParams(params))
	return res, db.HandleDBError(err)
}

func (r *repository) ListVariantsByProductIds(ctx context.Context, params *dto.ListVariantsByProductIdsParams) ([]*dto.ListVariantsByProductIdsResult, error) {
	rows, err := r.q.ListVariantsByProductIds(ctx, r.mapper.ToListVariantsByProductIdsParams(params))
	return r.mapper.ToListVariantsByProductIdsResult(rows), db.HandleDBError(err)
}
