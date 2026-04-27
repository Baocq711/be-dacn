package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/product-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/product-service/internal/domains/review/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/db"
)

type Repository interface {
	CreateReview(context.Context, *dto.CreateReviewParams) (*dto.CreateReviewResult, error)
	GetReviewById(context.Context, *dto.GetReviewByIdParams) (*dto.GetReviewByIdResult, error)
	ListApprovedReviewsByProductId(context.Context, *dto.ListApprovedReviewsByProductIdParams) ([]*dto.ListApprovedReviewsByProductIdResult, error)
	CountApprovedReviewsByProductId(context.Context, *dto.CountApprovedReviewsByProductIdParams) (int64, error)
	GetProductRatingStats(context.Context, *dto.GetProductRatingStatsParams) (*dto.GetProductRatingStatsResult, error)
	ApproveReview(context.Context, *dto.ApproveReviewParams) (*dto.ApproveReviewResult, error)
	ModerateReview(context.Context, *dto.ModerateReviewParams) (*dto.ModerateReviewResult, error)
	ListReviews(context.Context, *dto.ListReviewsParams) ([]*dto.ListReviewsResult, error)
	CountReviews(context.Context, *dto.CountReviewsParams) (int64, error)
	DeleteReview(context.Context, *dto.DeleteReviewParams) error
	CheckUserReviewedOrder(context.Context, *dto.CheckUserReviewedOrderParams) (bool, error)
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

func (r *repository) CreateReview(ctx context.Context, params *dto.CreateReviewParams) (*dto.CreateReviewResult, error) {
	res, err := r.q.CreateReview(ctx, r.mapper.ToCreateReviewParams(params))
	return r.mapper.ToCreateReviewResult(res), db.HandleDBError(err)
}

func (r *repository) GetReviewById(ctx context.Context, params *dto.GetReviewByIdParams) (*dto.GetReviewByIdResult, error) {
	res, err := r.q.GetReviewById(ctx, r.mapper.ToGetReviewByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrReviewNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToGetReviewByIdResult(res), nil
}

func (r *repository) ListApprovedReviewsByProductId(ctx context.Context, params *dto.ListApprovedReviewsByProductIdParams) ([]*dto.ListApprovedReviewsByProductIdResult, error) {
	rows, err := r.q.ListApprovedReviewsByProductId(ctx, r.mapper.ToListApprovedReviewsByProductIdParams(params))
	return r.mapper.ToListApprovedReviewsByProductIdResult(rows), db.HandleDBError(err)
}

func (r *repository) CountApprovedReviewsByProductId(ctx context.Context, params *dto.CountApprovedReviewsByProductIdParams) (int64, error) {
	res, err := r.q.CountApprovedReviewsByProductId(ctx, r.mapper.ToCountApprovedReviewsByProductIdParams(params))
	return res, db.HandleDBError(err)
}

func (r *repository) GetProductRatingStats(ctx context.Context, params *dto.GetProductRatingStatsParams) (*dto.GetProductRatingStatsResult, error) {
	res, err := r.q.GetProductRatingStats(ctx, r.mapper.ToGetProductRatingStatsParams(params))
	return r.mapper.ToGetProductRatingStatsResult(res), db.HandleDBError(err)
}

func (r *repository) ApproveReview(ctx context.Context, params *dto.ApproveReviewParams) (*dto.ApproveReviewResult, error) {
	res, err := r.q.ApproveReview(ctx, r.mapper.ToApproveReviewParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrReviewNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToApproveReviewResult(res), nil
}

func (r *repository) ModerateReview(ctx context.Context, params *dto.ModerateReviewParams) (*dto.ModerateReviewResult, error) {
	res, err := r.q.ModerateReview(ctx, r.mapper.ToModerateReviewParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrReviewNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToModerateReviewResult(res), nil
}

func (r *repository) ListReviews(ctx context.Context, params *dto.ListReviewsParams) ([]*dto.ListReviewsResult, error) {
	rows, err := r.q.ListReviews(ctx, r.mapper.ToListReviewsParams(params))
	return r.mapper.ToListReviewsResult(rows), db.HandleDBError(err)
}

func (r *repository) CountReviews(ctx context.Context, params *dto.CountReviewsParams) (int64, error) {
	res, err := r.q.CountReviews(ctx, r.mapper.ToCountReviewsParams(params))
	return res, db.HandleDBError(err)
}

func (r *repository) DeleteReview(ctx context.Context, params *dto.DeleteReviewParams) error {
	return db.HandleDBError(r.q.DeleteReview(ctx, r.mapper.ToDeleteReviewParams(params)))
}

func (r *repository) CheckUserReviewedOrder(ctx context.Context, params *dto.CheckUserReviewedOrderParams) (bool, error) {
	res, err := r.q.CheckUserReviewedOrder(ctx, r.mapper.ToCheckUserReviewedOrderParams(params))
	return res, db.HandleDBError(err)
}
