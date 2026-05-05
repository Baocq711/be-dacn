package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/cart-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/cart-service/internal/domains/cart/v1/dto"
	dberrors "github.com/Baocq711/be-dacn/shared/pkg/errors/db"
)

type Repository interface {
	CreateCart(context.Context, *dto.CreateCartParams) (*dto.CartResult, error)
	GetActiveCartByUserId(context.Context, *dto.GetActiveCartByUserIdParams) (*dto.CartResult, error)
	GetCartById(context.Context, *dto.GetCartByIdParams) (*dto.CartResult, error)
	GetCartByIdAndUserId(context.Context, *dto.GetCartByIdAndUserIdParams) (*dto.CartResult, error)
	CountCartsByUserId(context.Context, *dto.CountCartsByUserIdParams) (int64, error)
	ListCartsByUserId(context.Context, *dto.ListCartsByUserIdParams) ([]*dto.CartResult, error)
	GetCartItemsByCartId(context.Context, *dto.GetCartItemsByCartIdParams) ([]*dto.CartItemResult, error)
	UpsertCartItem(context.Context, *dto.UpsertCartItemParams) (*dto.CartItemResult, error)
	GetCartItemByIdAndUserId(context.Context, *dto.GetCartItemByIdAndUserIdParams) (*dto.CartItemResult, error)
	UpdateCartItemQuantityByIdAndUserId(context.Context, *dto.UpdateCartItemQuantityByIdAndUserIdParams) (*dto.CartItemResult, error)
	RemoveCartItemByIdAndUserId(context.Context, *dto.RemoveCartItemByIdAndUserIdParams) (int64, error)
	ClearCartByIdAndUserId(context.Context, *dto.ClearCartByIdAndUserIdParams) (int64, error)
	CheckoutCartByIdAndUserId(context.Context, *dto.CheckoutCartByIdAndUserIdParams) (int64, error)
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

func (r *repository) CreateCart(ctx context.Context, params *dto.CreateCartParams) (*dto.CartResult, error) {
	res, err := r.querier.CreateCart(ctx, r.mapper.ToCreateCartParams(params))
	if dbError := dberrors.HandleDBError(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToCartResult(res), nil
}

func (r *repository) GetActiveCartByUserId(ctx context.Context, params *dto.GetActiveCartByUserIdParams) (*dto.CartResult, error) {
	res, err := r.querier.GetActiveCartByUserId(ctx, r.mapper.ToGetActiveCartByUserIdParams(params))
	if dbError := dberrors.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, dberrors.ErrNotFound) {
			return nil, ErrCartNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToCartResultFromActive(res), nil
}

func (r *repository) GetCartById(ctx context.Context, params *dto.GetCartByIdParams) (*dto.CartResult, error) {
	res, err := r.querier.GetCartById(ctx, r.mapper.ToGetCartByIdParams(params))
	if dbError := dberrors.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, dberrors.ErrNotFound) {
			return nil, ErrCartNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToCartResultFromById(res), nil
}

func (r *repository) GetCartByIdAndUserId(ctx context.Context, params *dto.GetCartByIdAndUserIdParams) (*dto.CartResult, error) {
	res, err := r.querier.GetCartByIdAndUserId(ctx, r.mapper.ToGetCartByIdAndUserIdParams(params))
	if dbError := dberrors.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, dberrors.ErrNotFound) {
			return nil, ErrCartNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToCartResultFromByIdAndUserId(res), nil
}

func (r *repository) CountCartsByUserId(ctx context.Context, params *dto.CountCartsByUserIdParams) (int64, error) {
	res, err := r.querier.CountCartsByUserId(ctx, r.mapper.ToCountCartsByUserIdParams(params))
	if dbError := dberrors.HandleDBError(err); dbError != nil {
		return 0, dbError
	}
	return res, nil
}

func (r *repository) ListCartsByUserId(ctx context.Context, params *dto.ListCartsByUserIdParams) ([]*dto.CartResult, error) {
	res, err := r.querier.ListCartsByUserId(ctx, r.mapper.ToListCartsByUserIdParams(params))
	if dbError := dberrors.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	results := r.mapper.ToCartResults(res)
	if results == nil {
		return []*dto.CartResult{}, nil
	}
	return results, nil
}

func (r *repository) GetCartItemsByCartId(ctx context.Context, params *dto.GetCartItemsByCartIdParams) ([]*dto.CartItemResult, error) {
	res, err := r.querier.GetCartItemsByCartId(ctx, r.mapper.ToGetCartItemsByCartIdParams(params))
	if dbError := dberrors.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	results := r.mapper.ToCartItemResults(res)
	if results == nil {
		return []*dto.CartItemResult{}, nil
	}
	return results, nil
}

func (r *repository) UpsertCartItem(ctx context.Context, params *dto.UpsertCartItemParams) (*dto.CartItemResult, error) {
	res, err := r.querier.UpsertCartItem(ctx, r.mapper.ToUpsertCartItemParams(params))
	if dbError := dberrors.HandleDBError(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToCartItemResult(res), nil
}

func (r *repository) GetCartItemByIdAndUserId(ctx context.Context, params *dto.GetCartItemByIdAndUserIdParams) (*dto.CartItemResult, error) {
	res, err := r.querier.GetCartItemByIdAndUserId(ctx, r.mapper.ToGetCartItemByIdAndUserIdParams(params))
	if dbError := dberrors.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, dberrors.ErrNotFound) {
			return nil, ErrCartItemNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToCartItemResultFromGet(res), nil
}

func (r *repository) UpdateCartItemQuantityByIdAndUserId(ctx context.Context, params *dto.UpdateCartItemQuantityByIdAndUserIdParams) (*dto.CartItemResult, error) {
	res, err := r.querier.UpdateCartItemQuantityByIdAndUserId(ctx, r.mapper.ToUpdateCartItemQuantityByIdAndUserIdParams(params))
	if dbError := dberrors.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, dberrors.ErrNotFound) {
			return nil, ErrCartItemNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToCartItemResultFromUpdate(res), nil
}

func (r *repository) RemoveCartItemByIdAndUserId(ctx context.Context, params *dto.RemoveCartItemByIdAndUserIdParams) (int64, error) {
	res, err := r.querier.RemoveCartItemByIdAndUserId(ctx, r.mapper.ToRemoveCartItemByIdAndUserIdParams(params))
	if dbError := dberrors.HandleDBError(err); dbError != nil {
		return 0, dbError
	}
	return res, nil
}

func (r *repository) ClearCartByIdAndUserId(ctx context.Context, params *dto.ClearCartByIdAndUserIdParams) (int64, error) {
	res, err := r.querier.ClearCartByIdAndUserId(ctx, r.mapper.ToClearCartByIdAndUserIdParams(params))
	if dbError := dberrors.HandleDBError(err); dbError != nil {
		return 0, dbError
	}
	return res, nil
}

func (r *repository) CheckoutCartByIdAndUserId(ctx context.Context, params *dto.CheckoutCartByIdAndUserIdParams) (int64, error) {
	res, err := r.querier.CheckoutCartByIdAndUserId(ctx, r.mapper.ToCheckoutCartByIdAndUserIdParams(params))
	if dbError := dberrors.HandleDBError(err); dbError != nil {
		return 0, dbError
	}
	return res, nil
}
