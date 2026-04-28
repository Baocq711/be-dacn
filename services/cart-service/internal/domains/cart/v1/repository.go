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
	q      sqlc.Querier
	mapper dto.RepositoryMapper
}

func NewRepository(q sqlc.Querier, mapper dto.RepositoryMapper) Repository {
	if mapper == nil {
		mapper = &dto.RepositoryMapperImpl{}
	}
	return &repository{
		q:      q,
		mapper: mapper,
	}
}

func (r *repository) CreateCart(ctx context.Context, params *dto.CreateCartParams) (*dto.CartResult, error) {
	res, err := r.q.CreateCart(ctx, r.mapper.ToCreateCartParams(params))
	if err != nil {
		return nil, dberrors.HandleDBError(err)
	}
	return r.mapper.ToCartResult(res), nil
}

func (r *repository) GetActiveCartByUserId(ctx context.Context, params *dto.GetActiveCartByUserIdParams) (*dto.CartResult, error) {
	res, err := r.q.GetActiveCartByUserId(ctx, r.mapper.ToGetActiveCartByUserIdParams(params))
	if err != nil {
		return nil, mapCartNotFound(err)
	}
	return r.mapper.ToCartResultFromActive(res), nil
}

func (r *repository) GetCartById(ctx context.Context, params *dto.GetCartByIdParams) (*dto.CartResult, error) {
	res, err := r.q.GetCartById(ctx, r.mapper.ToGetCartByIdParams(params))
	if err != nil {
		return nil, mapCartNotFound(err)
	}
	return r.mapper.ToCartResultFromById(res), nil
}

func (r *repository) GetCartByIdAndUserId(ctx context.Context, params *dto.GetCartByIdAndUserIdParams) (*dto.CartResult, error) {
	res, err := r.q.GetCartByIdAndUserId(ctx, r.mapper.ToGetCartByIdAndUserIdParams(params))
	if err != nil {
		return nil, mapCartNotFound(err)
	}
	return r.mapper.ToCartResultFromByIdAndUserId(res), nil
}

func (r *repository) CountCartsByUserId(ctx context.Context, params *dto.CountCartsByUserIdParams) (int64, error) {
	res, err := r.q.CountCartsByUserId(ctx, r.mapper.ToCountCartsByUserIdParams(params))
	if err != nil {
		return 0, dberrors.HandleDBError(err)
	}
	return res, nil
}

func (r *repository) ListCartsByUserId(ctx context.Context, params *dto.ListCartsByUserIdParams) ([]*dto.CartResult, error) {
	res, err := r.q.ListCartsByUserId(ctx, r.mapper.ToListCartsByUserIdParams(params))
	if err != nil {
		return nil, dberrors.HandleDBError(err)
	}
	return r.mapper.ToCartResults(res), nil
}

func (r *repository) GetCartItemsByCartId(ctx context.Context, params *dto.GetCartItemsByCartIdParams) ([]*dto.CartItemResult, error) {
	res, err := r.q.GetCartItemsByCartId(ctx, r.mapper.ToGetCartItemsByCartIdParams(params))
	if err != nil {
		return nil, dberrors.HandleDBError(err)
	}
	return r.mapper.ToCartItemResults(res), nil
}

func (r *repository) UpsertCartItem(ctx context.Context, params *dto.UpsertCartItemParams) (*dto.CartItemResult, error) {
	res, err := r.q.UpsertCartItem(ctx, r.mapper.ToUpsertCartItemParams(params))
	if err != nil {
		return nil, dberrors.HandleDBError(err)
	}
	return r.mapper.ToCartItemResult(res), nil
}

func (r *repository) GetCartItemByIdAndUserId(ctx context.Context, params *dto.GetCartItemByIdAndUserIdParams) (*dto.CartItemResult, error) {
	res, err := r.q.GetCartItemByIdAndUserId(ctx, r.mapper.ToGetCartItemByIdAndUserIdParams(params))
	if err != nil {
		return nil, mapCartItemNotFound(err)
	}
	return r.mapper.ToCartItemResultFromGet(res), nil
}

func (r *repository) UpdateCartItemQuantityByIdAndUserId(ctx context.Context, params *dto.UpdateCartItemQuantityByIdAndUserIdParams) (*dto.CartItemResult, error) {
	res, err := r.q.UpdateCartItemQuantityByIdAndUserId(ctx, r.mapper.ToUpdateCartItemQuantityByIdAndUserIdParams(params))
	if err != nil {
		return nil, mapCartItemNotFound(err)
	}
	return r.mapper.ToCartItemResultFromUpdate(res), nil
}

func (r *repository) RemoveCartItemByIdAndUserId(ctx context.Context, params *dto.RemoveCartItemByIdAndUserIdParams) (int64, error) {
	res, err := r.q.RemoveCartItemByIdAndUserId(ctx, r.mapper.ToRemoveCartItemByIdAndUserIdParams(params))
	if err != nil {
		return 0, dberrors.HandleDBError(err)
	}
	return res, nil
}

func (r *repository) ClearCartByIdAndUserId(ctx context.Context, params *dto.ClearCartByIdAndUserIdParams) (int64, error) {
	res, err := r.q.ClearCartByIdAndUserId(ctx, r.mapper.ToClearCartByIdAndUserIdParams(params))
	if err != nil {
		return 0, dberrors.HandleDBError(err)
	}
	return res, nil
}

func (r *repository) CheckoutCartByIdAndUserId(ctx context.Context, params *dto.CheckoutCartByIdAndUserIdParams) (int64, error) {
	res, err := r.q.CheckoutCartByIdAndUserId(ctx, r.mapper.ToCheckoutCartByIdAndUserIdParams(params))
	if err != nil {
		return 0, dberrors.HandleDBError(err)
	}
	return res, nil
}

func mapCartNotFound(err error) error {
	err = dberrors.HandleDBError(err)
	if errors.Is(err, dberrors.ErrNotFound) {
		return ErrCartNotFound
	}
	return err
}

func mapCartItemNotFound(err error) error {
	err = dberrors.HandleDBError(err)
	if errors.Is(err, dberrors.ErrNotFound) {
		return ErrCartItemNotFound
	}
	return err
}
