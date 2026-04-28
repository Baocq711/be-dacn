package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/product-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/product-service/internal/domains/category/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/db"
)

type Repository interface {
	CheckCategoryHasChildren(context.Context, *dto.CheckCategoryHasChildrenParams) (bool, error)
	CheckCategoryHasProducts(context.Context, *dto.CheckCategoryHasProductsParams) (bool, error)
	CheckCategoryExistsById(context.Context, *dto.CheckCategoryExistsByIdParams) (bool, error)
	CheckCategoryExistsBySlug(context.Context, *dto.CheckCategoryExistsBySlugParams) (bool, error)
	CountCategories(context.Context, *dto.CountCategoriesParams) (int64, error)
	CreateCategory(context.Context, *dto.CreateCategoryParams) (*dto.CreateCategoryResult, error)
	DeleteCategory(context.Context, *dto.DeleteCategoryParams) error
	GetCategoryById(context.Context, *dto.GetCategoryByIdParams) (*dto.GetCategoryByIdResult, error)
	GetCategoryBySlug(context.Context, *dto.GetCategoryBySlugParams) (*dto.GetCategoryBySlugResult, error)
	ListCategories(context.Context, *dto.ListCategoriesParams) ([]*dto.ListCategoriesResult, error)
	UpdateCategory(context.Context, *dto.UpdateCategoryParams) (*dto.UpdateCategoryResult, error)
	UpdateDescendantPaths(context.Context, *dto.UpdateDescendantPathsParams) error
	GetCategoryPathById(context.Context, *dto.GetCategoryPathByIdParams) (*dto.GetCategoryPathByIdResult, error)
	GetCategoryPathBySlug(context.Context, *dto.GetCategoryPathBySlugParams) (*dto.GetCategoryPathBySlugResult, error)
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

func (r *repository) CheckCategoryHasChildren(ctx context.Context, params *dto.CheckCategoryHasChildrenParams) (bool, error) {
	res, err := r.q.CheckCategoryHasChildren(ctx, r.mapper.ToCheckCategoryHasChildrenParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return false, dbError
	}

	return res, nil
}

func (r *repository) CheckCategoryHasProducts(ctx context.Context, params *dto.CheckCategoryHasProductsParams) (bool, error) {
	res, err := r.q.CheckCategoryHasProducts(ctx, r.mapper.ToCheckCategoryHasProductsParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return false, dbError
	}

	return res, nil
}

func (r *repository) CheckCategoryExistsById(ctx context.Context, params *dto.CheckCategoryExistsByIdParams) (bool, error) {
	res, err := r.q.CheckCategoryExistsById(ctx, r.mapper.ToCheckCategoryExistsByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return false, dbError
	}

	return res, nil
}

func (r *repository) CheckCategoryExistsBySlug(ctx context.Context, params *dto.CheckCategoryExistsBySlugParams) (bool, error) {
	res, err := r.q.CheckCategoryExistsBySlug(ctx, r.mapper.ToCheckCategoryExistsBySlugParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return false, dbError
	}

	return res, nil
}

func (r *repository) CountCategories(ctx context.Context, params *dto.CountCategoriesParams) (int64, error) {
	res, err := r.q.CountCategories(ctx, r.mapper.ToCountCategoriesParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return 0, dbError
	}

	return res, nil
}

func (r *repository) CreateCategory(ctx context.Context, params *dto.CreateCategoryParams) (*dto.CreateCategoryResult, error) {
	res, err := r.q.CreateCategory(ctx, r.mapper.ToCreateCategoryParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrUniqueViolation) {
			return nil, ErrCategorySlugAlreadyExists
		}
		return nil, dbError
	}

	return r.mapper.ToCreateCategoryResult(res), nil
}

func (r *repository) DeleteCategory(ctx context.Context, params *dto.DeleteCategoryParams) error {
	_, err := r.q.GetCategoryById(ctx, r.mapper.ToGetCategoryByIdParams(&dto.GetCategoryByIdParams{
		CategoryId: params.CategoryId,
	}))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return ErrCategoryNotFound
		}
		return dbError
	}

	return db.HandleDBError(r.q.DeleteCategory(ctx, r.mapper.ToDeleteCategoryParams(params)))
}

func (r *repository) GetCategoryById(ctx context.Context, params *dto.GetCategoryByIdParams) (*dto.GetCategoryByIdResult, error) {
	res, err := r.q.GetCategoryById(ctx, r.mapper.ToGetCategoryByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrCategoryNotFound
		}
		return nil, dbError
	}

	return r.mapper.ToGetCategoryByIdResult(res), nil
}

func (r *repository) GetCategoryBySlug(ctx context.Context, params *dto.GetCategoryBySlugParams) (*dto.GetCategoryBySlugResult, error) {
	res, err := r.q.GetCategoryBySlug(ctx, r.mapper.ToGetCategoryBySlugParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrCategoryNotFound
		}
		return nil, dbError
	}

	return r.mapper.ToGetCategoryBySlugResult(res), nil
}

func (r *repository) ListCategories(ctx context.Context, params *dto.ListCategoriesParams) ([]*dto.ListCategoriesResult, error) {
	res, err := r.q.ListCategories(ctx, r.mapper.ToListCategoriesParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	results := r.mapper.ToListCategoriesResult(res)
	if results == nil {
		return []*dto.ListCategoriesResult{}, nil
	}

	return results, nil
}

func (r *repository) UpdateCategory(ctx context.Context, params *dto.UpdateCategoryParams) (*dto.UpdateCategoryResult, error) {
	res, err := r.q.UpdateCategory(ctx, r.mapper.ToUpdateCategoryParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrCategoryNotFound
		}
		if errors.Is(dbError, db.ErrUniqueViolation) {
			return nil, ErrCategorySlugAlreadyExists
		}
		return nil, dbError
	}

	return r.mapper.ToUpdateCategoryResult(res), nil
}

func (r *repository) UpdateDescendantPaths(ctx context.Context, params *dto.UpdateDescendantPathsParams) error {
	return db.HandleDBError(r.q.UpdateDescendantPaths(ctx, r.mapper.ToUpdateDescendantPathsParams(params)))
}

func (r *repository) GetCategoryPathById(ctx context.Context, params *dto.GetCategoryPathByIdParams) (*dto.GetCategoryPathByIdResult, error) {
	path, err := r.q.GetCategoryPathById(ctx, r.mapper.ToGetCategoryPathByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrCategoryNotFound
		}
		return nil, dbError
	}

	return &dto.GetCategoryPathByIdResult{Path: path}, nil
}

func (r *repository) GetCategoryPathBySlug(ctx context.Context, params *dto.GetCategoryPathBySlugParams) (*dto.GetCategoryPathBySlugResult, error) {
	path, err := r.q.GetCategoryPathBySlug(ctx, r.mapper.ToGetCategoryPathBySlugParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrCategoryNotFound
		}
		return nil, dbError
	}

	return &dto.GetCategoryPathBySlugResult{Path: path}, nil
}
