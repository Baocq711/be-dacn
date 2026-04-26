package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/auth-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/auth-service/internal/domains/loyalty/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/db"
)

type Repository interface {
	GetUserLoyaltyPoints(context.Context, *dto.GetUserLoyaltyPointsParams) (int64, error)
	UpdateUserLoyaltyPoints(context.Context, *dto.UpdateUserLoyaltyPointsParams) (int64, error)
	CreatePointTransaction(context.Context, *dto.CreatePointTransactionParams) (*dto.CreatePointTransactionResult, error)
	ListPointTransactions(context.Context, *dto.ListPointTransactionsParams) ([]*dto.ListPointTransactionsResult, error)
	CountPointTransactions(context.Context, *dto.CountPointTransactionsParams) (int64, error)
	GetPointTransactionByReference(context.Context, *dto.GetPointTransactionByReferenceParams) (*dto.GetPointTransactionByReferenceResult, error)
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

func (r *repository) GetUserLoyaltyPoints(ctx context.Context, params *dto.GetUserLoyaltyPointsParams) (int64, error) {
	res, err := r.q.GetUserLoyaltyPoints(ctx, r.mapper.ToGetUserLoyaltyPointsParams(params))
	if err != nil {
		if dbError := db.HandleDBError(err); dbError != nil {
			if errors.Is(dbError, db.ErrNotFound) {
				return 0, ErrUserNotFound
			}
			return 0, dbError
		}
	}
	return res, nil
}

func (r *repository) UpdateUserLoyaltyPoints(ctx context.Context, params *dto.UpdateUserLoyaltyPointsParams) (int64, error) {
	res, err := r.q.UpdateUserLoyaltyPoints(ctx, r.mapper.ToUpdateUserLoyaltyPointsParams(params))
	if err != nil {
		if dbError := db.HandleDBError(err); dbError != nil {
			if errors.Is(dbError, db.ErrNotFound) {
				return 0, ErrInsufficientPoints
			}
			return 0, dbError
		}
	}
	return res, nil
}

func (r *repository) CreatePointTransaction(ctx context.Context, params *dto.CreatePointTransactionParams) (*dto.CreatePointTransactionResult, error) {
	res, err := r.q.CreatePointTransaction(ctx, r.mapper.ToCreatePointTransactionParams(params))
	if err != nil {
		if dbError := db.HandleDBError(err); dbError != nil {
			return nil, dbError
		}
	}
	return r.mapper.ToCreatePointTransactionResult(res), nil
}

func (r *repository) ListPointTransactions(ctx context.Context, params *dto.ListPointTransactionsParams) ([]*dto.ListPointTransactionsResult, error) {
	res, err := r.q.ListPointTransactions(ctx, r.mapper.ToListPointTransactionsParams(params))
	if err != nil {
		if dbError := db.HandleDBError(err); dbError != nil {
			return nil, dbError
		}
	}
	return r.mapper.ToListPointTransactionsResults(res), nil
}

func (r *repository) CountPointTransactions(ctx context.Context, params *dto.CountPointTransactionsParams) (int64, error) {
	res, err := r.q.CountPointTransactions(ctx, r.mapper.ToCountPointTransactionsParams(params))
	if err != nil {
		if dbError := db.HandleDBError(err); dbError != nil {
			return 0, dbError
		}
	}
	return res, nil
}

func (r *repository) GetPointTransactionByReference(ctx context.Context, params *dto.GetPointTransactionByReferenceParams) (*dto.GetPointTransactionByReferenceResult, error) {
	res, err := r.q.GetPointTransactionByReference(ctx, r.mapper.ToGetPointTransactionByReferenceParams(params))
	if err != nil {
		if dbError := db.HandleDBError(err); dbError != nil {
			if errors.Is(dbError, db.ErrNotFound) {
				return nil, ErrPointTransactionNotFound
			}
			return nil, dbError
		}
	}
	return r.mapper.ToGetPointTransactionByReferenceResult(res), nil
}
