package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/order-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/order-service/internal/domains/return/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/db"
	"github.com/google/uuid"
)

type Repository interface {
	CreateReturnRequest(context.Context, *dto.CreateReturnRequestParams) (*dto.CreateReturnRequestResult, error)
	CreateReturnRequestItem(context.Context, *dto.CreateReturnRequestItemParams) (*dto.CreateReturnRequestItemResult, error)
	GetReturnRequestById(context.Context, *dto.GetReturnRequestByIdParams) (*dto.GetReturnRequestByIdResult, error)
	ListReturnRequestItems(context.Context, *dto.ListReturnRequestItemsParams) ([]*dto.ListReturnRequestItemsResult, error)
	ListReturnRequestsByUser(context.Context, *dto.ListReturnRequestsByUserParams) ([]*dto.ListReturnRequestsByUserResult, error)
	CountReturnRequestsByUser(context.Context, *dto.CountReturnRequestsByUserParams) (int64, error)
	ListReturnRequestsForAdmin(context.Context, *dto.ListReturnRequestsForAdminParams) ([]*dto.ListReturnRequestsForAdminResult, error)
	CountReturnRequestsForAdmin(context.Context, *dto.CountReturnRequestsForAdminParams) (int64, error)
	UpdateReturnRequestStatus(context.Context, *dto.UpdateReturnRequestStatusParams) (*dto.UpdateReturnRequestStatusResult, error)
	CheckReturnExistsForOrder(context.Context, *dto.CheckReturnExistsForOrderParams) (bool, error)
	SumReturnedQuantityByOrderItem(context.Context, *dto.SumReturnedQuantityByOrderItemParams) (int64, error)
}

type repository struct {
	q      sqlc.Querier
	mapper dto.RepositoryMapper
}

func NewRepository(q sqlc.Querier, mapper dto.RepositoryMapper) Repository {
	return &repository{q: q, mapper: mapper}
}

func (r *repository) CreateReturnRequest(ctx context.Context, params *dto.CreateReturnRequestParams) (*dto.CreateReturnRequestResult, error) {
	if params.ReturnRequestId == nil || *params.ReturnRequestId == uuid.Nil {
		newID, _ := uuid.NewV7()
		params.ReturnRequestId = &newID
	}
	res, err := r.q.CreateReturnRequest(ctx, r.mapper.ToCreateReturnRequestParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToCreateReturnRequestResult(res), nil
}

func (r *repository) CreateReturnRequestItem(ctx context.Context, params *dto.CreateReturnRequestItemParams) (*dto.CreateReturnRequestItemResult, error) {
	if params.ReturnRequestItemId == nil || *params.ReturnRequestItemId == uuid.Nil {
		newID, _ := uuid.NewV7()
		params.ReturnRequestItemId = &newID
	}
	res, err := r.q.CreateReturnRequestItem(ctx, r.mapper.ToCreateReturnRequestItemParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}
	return r.mapper.ToCreateReturnRequestItemResult(res), nil
}

func (r *repository) GetReturnRequestById(ctx context.Context, params *dto.GetReturnRequestByIdParams) (*dto.GetReturnRequestByIdResult, error) {
	res, err := r.q.GetReturnRequestById(ctx, r.mapper.ToGetReturnRequestByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrReturnRequestNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToGetReturnRequestByIdResult(res), nil
}

func (r *repository) ListReturnRequestItems(ctx context.Context, params *dto.ListReturnRequestItemsParams) ([]*dto.ListReturnRequestItemsResult, error) {
	res, err := r.q.ListReturnRequestItems(ctx, r.mapper.ToListReturnRequestItemsParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}
	results := r.mapper.ToListReturnRequestItemsResult(res)
	if results == nil {
		return []*dto.ListReturnRequestItemsResult{}, nil
	}
	return results, nil
}

func (r *repository) ListReturnRequestsByUser(ctx context.Context, params *dto.ListReturnRequestsByUserParams) ([]*dto.ListReturnRequestsByUserResult, error) {
	res, err := r.q.ListReturnRequestsByUser(ctx, r.mapper.ToListReturnRequestsByUserParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}
	results := r.mapper.ToListReturnRequestsByUserResult(res)
	if results == nil {
		return []*dto.ListReturnRequestsByUserResult{}, nil
	}
	return results, nil
}

func (r *repository) CountReturnRequestsByUser(ctx context.Context, params *dto.CountReturnRequestsByUserParams) (int64, error) {
	res, err := r.q.CountReturnRequestsByUser(ctx, r.mapper.ToCountReturnRequestsByUserParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return 0, dbError
	}
	return res, nil
}

func (r *repository) ListReturnRequestsForAdmin(ctx context.Context, params *dto.ListReturnRequestsForAdminParams) ([]*dto.ListReturnRequestsForAdminResult, error) {
	res, err := r.q.ListReturnRequestsForAdmin(ctx, r.mapper.ToListReturnRequestsForAdminParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}
	results := r.mapper.ToListReturnRequestsForAdminResult(res)
	if results == nil {
		return []*dto.ListReturnRequestsForAdminResult{}, nil
	}
	return results, nil
}

func (r *repository) CountReturnRequestsForAdmin(ctx context.Context, params *dto.CountReturnRequestsForAdminParams) (int64, error) {
	res, err := r.q.CountReturnRequestsForAdmin(ctx, r.mapper.ToCountReturnRequestsForAdminParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return 0, dbError
	}
	return res, nil
}

func (r *repository) UpdateReturnRequestStatus(ctx context.Context, params *dto.UpdateReturnRequestStatusParams) (*dto.UpdateReturnRequestStatusResult, error) {
	res, err := r.q.UpdateReturnRequestStatus(ctx, r.mapper.ToUpdateReturnRequestStatusParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrReturnRequestNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToUpdateReturnRequestStatusResult(res), nil
}

func (r *repository) CheckReturnExistsForOrder(ctx context.Context, params *dto.CheckReturnExistsForOrderParams) (bool, error) {
	res, err := r.q.CheckReturnExistsForOrder(ctx, r.mapper.ToCheckReturnExistsForOrderParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return false, dbError
	}
	return res, nil
}

func (r *repository) SumReturnedQuantityByOrderItem(ctx context.Context, params *dto.SumReturnedQuantityByOrderItemParams) (int64, error) {
	res, err := r.q.SumReturnedQuantityByOrderItem(ctx, r.mapper.ToSumReturnedQuantityByOrderItemParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return 0, dbError
	}
	return res, nil
}
