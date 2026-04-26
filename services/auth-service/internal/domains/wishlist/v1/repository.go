package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/auth-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/auth-service/internal/domains/wishlist/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/db"
)

type Repository interface {
	GetWishlistByUserId(context.Context, *dto.GetWishlistByUserIdParams) ([]*dto.GetWishlistByUserIdResult, error)
	CountWishlistByUserId(context.Context, *dto.CountWishlistByUserIdParams) (int64, error)
	AddToWishlist(context.Context, *dto.AddToWishlistParams) error
	RemoveFromWishlist(context.Context, *dto.RemoveFromWishlistParams) (int64, error)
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

func (r *repository) GetWishlistByUserId(ctx context.Context, params *dto.GetWishlistByUserIdParams) ([]*dto.GetWishlistByUserIdResult, error) {
	res, err := r.q.GetWishlistByUserId(ctx, r.mapper.ToGetWishlistByUserIdParams(params))
	if err != nil {
		return nil, db.HandleDBError(err)
	}
	return r.mapper.ToGetWishlistByUserIdResults(res), nil
}

func (r *repository) CountWishlistByUserId(ctx context.Context, params *dto.CountWishlistByUserIdParams) (int64, error) {
	res, err := r.q.CountWishlistByUserId(ctx, r.mapper.ToCountWishlistByUserIdParams(params))
	if err != nil {
		return 0, db.HandleDBError(err)
	}
	return res, nil
}

func (r *repository) AddToWishlist(ctx context.Context, params *dto.AddToWishlistParams) error {
	_, err := r.q.AddToWishlist(ctx, r.mapper.ToAddToWishlistParams(params))
	if err != nil {
		return db.HandleDBError(err)
	}
	return nil
}

func (r *repository) RemoveFromWishlist(ctx context.Context, params *dto.RemoveFromWishlistParams) (int64, error) {
	res, err := r.q.RemoveFromWishlist(ctx, r.mapper.ToRemoveFromWishlistParams(params))
	if err != nil {
		return 0, db.HandleDBError(err)
	}
	return res, nil
}
