package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/product-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/product-service/internal/domains/promotion/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/db"
	"github.com/google/uuid"
)

type Repository interface {
	CreatePromotion(context.Context, *dto.CreatePromotionParams) (*dto.CreatePromotionResult, error)
	GetPromotionById(context.Context, *dto.GetPromotionByIdParams) (*dto.GetPromotionByIdResult, error)
	GetPromotionByCouponCode(context.Context, *dto.GetPromotionByCouponCodeParams) (*dto.GetPromotionByCouponCodeResult, error)
	ListPromotions(context.Context, *dto.ListPromotionsParams) ([]*dto.ListPromotionsResult, error)
	CountPromotions(context.Context, *dto.CountPromotionsParams) (int64, error)
	UpdatePromotion(context.Context, *dto.UpdatePromotionParams) (*dto.UpdatePromotionResult, error)
	DeletePromotion(context.Context, *dto.DeletePromotionParams) error
	GetActivePromotions(context.Context) ([]*dto.GetActivePromotionsResult, error)
	GetActivePromotionsByProductId(context.Context, *dto.GetActivePromotionsByProductIdParams) ([]*dto.GetActivePromotionsByProductIdResult, error)
	IncrementPromotionUsageCount(context.Context, *dto.IncrementPromotionUsageCountParams) error
	AddPromotionProduct(context.Context, *dto.AddPromotionProductParams) error
	RemovePromotionProducts(context.Context, *dto.RemovePromotionProductsParams) error
	ListProductIdsByPromotionId(context.Context, *dto.ListProductIdsByPromotionIdParams) ([]uuid.UUID, error)
	CheckPromotionAppliesToProduct(context.Context, *dto.CheckPromotionAppliesToProductParams) (bool, error)
	CreatePromotionUsage(context.Context, *dto.CreatePromotionUsageParams) (*dto.CreatePromotionUsageResult, error)
	ReservePromotionUsage(context.Context, *dto.ReservePromotionUsageParams) (int64, error)
	GetPromotionUsageStats(context.Context, *dto.GetPromotionUsageStatsParams) (*dto.GetPromotionUsageStatsResult, error)
	ListRecentPromotionUsages(context.Context, *dto.ListRecentPromotionUsagesParams) ([]*dto.ListRecentPromotionUsagesResult, error)
	CountUserPromotionUsages(context.Context, *dto.CountUserPromotionUsagesParams) (int64, error)
	AddPromotionCategory(context.Context, *dto.AddPromotionCategoryParams) error
	RemovePromotionCategories(context.Context, *dto.RemovePromotionCategoriesParams) error
	ListCategoryIdsByPromotionId(context.Context, *dto.ListCategoryIdsByPromotionIdParams) ([]uuid.UUID, error)
	CheckPromotionAppliesToCategory(context.Context, *dto.CheckPromotionAppliesToCategoryParams) (bool, error)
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

func (r *repository) CreatePromotion(ctx context.Context, params *dto.CreatePromotionParams) (*dto.CreatePromotionResult, error) {
	res, err := r.q.CreatePromotion(ctx, r.mapper.ToCreatePromotionParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrUniqueViolation) {
			return nil, ErrCouponCodeAlreadyExists
		}
		return nil, dbError
	}

	return r.mapper.ToCreatePromotionResult(res), nil
}

func (r *repository) GetPromotionById(ctx context.Context, params *dto.GetPromotionByIdParams) (*dto.GetPromotionByIdResult, error) {
	res, err := r.q.GetPromotionById(ctx, r.mapper.ToGetPromotionByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrPromotionNotFound
		}
		return nil, dbError
	}

	return r.mapper.ToGetPromotionByIdResult(res), nil
}

func (r *repository) GetPromotionByCouponCode(ctx context.Context, params *dto.GetPromotionByCouponCodeParams) (*dto.GetPromotionByCouponCodeResult, error) {
	res, err := r.q.GetPromotionByCouponCode(ctx, r.mapper.ToGetPromotionByCouponCodeParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrPromotionNotFound
		}
		return nil, dbError
	}

	return r.mapper.ToGetPromotionByCouponCodeResult(res), nil
}

func (r *repository) ListPromotions(ctx context.Context, params *dto.ListPromotionsParams) ([]*dto.ListPromotionsResult, error) {
	res, err := r.q.ListPromotions(ctx, r.mapper.ToListPromotionsParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	results := r.mapper.ToListPromotionsResult(res)
	if results == nil {
		return []*dto.ListPromotionsResult{}, nil
	}

	return results, nil
}

func (r *repository) CountPromotions(ctx context.Context, params *dto.CountPromotionsParams) (int64, error) {
	res, err := r.q.CountPromotions(ctx, r.mapper.ToCountPromotionsParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return 0, dbError
	}

	return res, nil
}

func (r *repository) UpdatePromotion(ctx context.Context, params *dto.UpdatePromotionParams) (*dto.UpdatePromotionResult, error) {
	res, err := r.q.UpdatePromotion(ctx, r.mapper.ToUpdatePromotionParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrPromotionNotFound
		}
		if errors.Is(dbError, db.ErrUniqueViolation) {
			return nil, ErrCouponCodeAlreadyExists
		}
		return nil, dbError
	}

	return r.mapper.ToUpdatePromotionResult(res), nil
}

func (r *repository) DeletePromotion(ctx context.Context, params *dto.DeletePromotionParams) error {
	_, err := r.q.GetPromotionById(ctx, r.mapper.ToGetPromotionByIdParams(&dto.GetPromotionByIdParams{
		PromotionId: params.PromotionId,
	}))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return ErrPromotionNotFound
		}
		return dbError
	}

	return db.HandleDBError(r.q.DeletePromotion(ctx, r.mapper.ToDeletePromotionParams(params)))
}

func (r *repository) GetActivePromotions(ctx context.Context) ([]*dto.GetActivePromotionsResult, error) {
	res, err := r.q.GetActivePromotions(ctx)
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	results := r.mapper.ToGetActivePromotionsResult(res)
	if results == nil {
		return []*dto.GetActivePromotionsResult{}, nil
	}

	return results, nil
}

func (r *repository) GetActivePromotionsByProductId(ctx context.Context, params *dto.GetActivePromotionsByProductIdParams) ([]*dto.GetActivePromotionsByProductIdResult, error) {
	res, err := r.q.GetActivePromotionsByProductId(ctx, r.mapper.ToGetActivePromotionsByProductIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	results := r.mapper.ToGetActivePromotionsByProductIdResult(res)
	if results == nil {
		return []*dto.GetActivePromotionsByProductIdResult{}, nil
	}

	return results, nil
}

func (r *repository) IncrementPromotionUsageCount(ctx context.Context, params *dto.IncrementPromotionUsageCountParams) error {
	return db.HandleDBError(r.q.IncrementPromotionUsageCount(ctx, r.mapper.ToIncrementPromotionUsageCountParams(params)))
}

func (r *repository) AddPromotionProduct(ctx context.Context, params *dto.AddPromotionProductParams) error {
	return db.HandleDBError(r.q.AddPromotionProduct(ctx, r.mapper.ToAddPromotionProductParams(params)))
}

func (r *repository) RemovePromotionProducts(ctx context.Context, params *dto.RemovePromotionProductsParams) error {
	return db.HandleDBError(r.q.RemovePromotionProducts(ctx, r.mapper.ToRemovePromotionProductsParams(params)))
}

func (r *repository) ListProductIdsByPromotionId(ctx context.Context, params *dto.ListProductIdsByPromotionIdParams) ([]uuid.UUID, error) {
	res, err := r.q.ListProductIdsByPromotionId(ctx, r.mapper.ToListProductIdsByPromotionIdParams(params))
	return res, db.HandleDBError(err)
}

func (r *repository) CheckPromotionAppliesToProduct(ctx context.Context, params *dto.CheckPromotionAppliesToProductParams) (bool, error) {
	res, err := r.q.CheckPromotionAppliesToProduct(ctx, r.mapper.ToCheckPromotionAppliesToProductParams(params))
	return res, db.HandleDBError(err)
}

func (r *repository) CreatePromotionUsage(ctx context.Context, params *dto.CreatePromotionUsageParams) (*dto.CreatePromotionUsageResult, error) {
	res, err := r.q.CreatePromotionUsage(ctx, r.mapper.ToCreatePromotionUsageParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	return r.mapper.ToCreatePromotionUsageResult(res), nil
}

// ReservePromotionUsage runs the atomic CTE that checks usage_limit and
// per_user_limit, increments usage_count, and inserts a promotion_usages
// row in one statement. Returns the number of usage rows inserted: 1 on
// success, 0 when a limit is hit. Caller treats 0 as "limit exceeded".
func (r *repository) ReservePromotionUsage(ctx context.Context, params *dto.ReservePromotionUsageParams) (int64, error) {
	reserved, err := r.q.ReservePromotionUsage(ctx, r.mapper.ToReservePromotionUsageParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return 0, dbError
	}
	return reserved, nil
}

func (r *repository) GetPromotionUsageStats(ctx context.Context, params *dto.GetPromotionUsageStatsParams) (*dto.GetPromotionUsageStatsResult, error) {
	res, err := r.q.GetPromotionUsageStats(ctx, r.mapper.ToGetPromotionUsageStatsParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	return r.mapper.ToGetPromotionUsageStatsResult(res), nil
}

func (r *repository) ListRecentPromotionUsages(ctx context.Context, params *dto.ListRecentPromotionUsagesParams) ([]*dto.ListRecentPromotionUsagesResult, error) {
	res, err := r.q.ListRecentPromotionUsages(ctx, r.mapper.ToListRecentPromotionUsagesParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	results := r.mapper.ToListRecentPromotionUsagesResult(res)
	if results == nil {
		return []*dto.ListRecentPromotionUsagesResult{}, nil
	}

	return results, nil
}

func (r *repository) CountUserPromotionUsages(ctx context.Context, params *dto.CountUserPromotionUsagesParams) (int64, error) {
	res, err := r.q.CountUserPromotionUsages(ctx, r.mapper.ToCountUserPromotionUsagesParams(params))
	return res, db.HandleDBError(err)
}

func (r *repository) AddPromotionCategory(ctx context.Context, params *dto.AddPromotionCategoryParams) error {
	return db.HandleDBError(r.q.AddPromotionCategory(ctx, r.mapper.ToAddPromotionCategoryParams(params)))
}

func (r *repository) RemovePromotionCategories(ctx context.Context, params *dto.RemovePromotionCategoriesParams) error {
	return db.HandleDBError(r.q.RemovePromotionCategories(ctx, r.mapper.ToRemovePromotionCategoriesParams(params)))
}

func (r *repository) ListCategoryIdsByPromotionId(ctx context.Context, params *dto.ListCategoryIdsByPromotionIdParams) ([]uuid.UUID, error) {
	res, err := r.q.ListCategoryIdsByPromotionId(ctx, r.mapper.ToListCategoryIdsByPromotionIdParams(params))
	return res, db.HandleDBError(err)
}

func (r *repository) CheckPromotionAppliesToCategory(ctx context.Context, params *dto.CheckPromotionAppliesToCategoryParams) (bool, error) {
	res, err := r.q.CheckPromotionAppliesToCategory(ctx, r.mapper.ToCheckPromotionAppliesToCategoryParams(params))
	return res, db.HandleDBError(err)
}
