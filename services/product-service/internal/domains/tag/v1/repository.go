package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/product-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/product-service/internal/domains/tag/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/db"
)

type Repository interface {
	CreateTag(context.Context, *dto.CreateTagParams) (*dto.CreateTagResult, error)
	GetTagById(context.Context, *dto.GetTagByIdParams) (*dto.GetTagByIdResult, error)
	GetTagBySlug(context.Context, *dto.GetTagBySlugParams) (*dto.GetTagBySlugResult, error)
	ListTags(context.Context, *dto.ListTagsParams) ([]*dto.ListTagsResult, error)
	CountTags(context.Context, *dto.CountTagsParams) (int64, error)
	CheckTagSlugExists(context.Context, *dto.CheckTagSlugExistsParams) (bool, error)
	UpdateTag(context.Context, *dto.UpdateTagParams) (*dto.UpdateTagResult, error)
	DeleteTag(context.Context, *dto.DeleteTagParams) error
	AddProductTag(context.Context, *dto.AddProductTagParams) error
	RemoveProductTag(context.Context, *dto.RemoveProductTagParams) error
	CheckProductTagExists(context.Context, *dto.CheckProductTagExistsParams) (bool, error)
	ListTagsByProductId(context.Context, *dto.ListTagsByProductIdParams) ([]*dto.ListTagsByProductIdResult, error)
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

func (r *repository) CreateTag(ctx context.Context, params *dto.CreateTagParams) (*dto.CreateTagResult, error) {
	res, err := r.q.CreateTag(ctx, r.mapper.ToCreateTagParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrUniqueViolation) {
			return nil, ErrTagSlugAlreadyExists
		}
		return nil, dbError
	}

	return r.mapper.ToCreateTagResult(res), nil
}

func (r *repository) GetTagById(ctx context.Context, params *dto.GetTagByIdParams) (*dto.GetTagByIdResult, error) {
	res, err := r.q.GetTagById(ctx, r.mapper.ToGetTagByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrTagNotFound
		}
		return nil, dbError
	}

	return r.mapper.ToGetTagByIdResult(res), nil
}

func (r *repository) GetTagBySlug(ctx context.Context, params *dto.GetTagBySlugParams) (*dto.GetTagBySlugResult, error) {
	res, err := r.q.GetTagBySlug(ctx, r.mapper.ToGetTagBySlugParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrTagNotFound
		}
		return nil, dbError
	}

	return r.mapper.ToGetTagBySlugResult(res), nil
}

func (r *repository) ListTags(ctx context.Context, params *dto.ListTagsParams) ([]*dto.ListTagsResult, error) {
	rows, err := r.q.ListTags(ctx, r.mapper.ToListTagsParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	results := r.mapper.ToListTagsResult(rows)
	if results == nil {
		return []*dto.ListTagsResult{}, nil
	}

	return results, nil
}

func (r *repository) CountTags(ctx context.Context, params *dto.CountTagsParams) (int64, error) {
	res, err := r.q.CountTags(ctx, r.mapper.ToCountTagsParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return 0, dbError
	}

	return res, nil
}

func (r *repository) CheckTagSlugExists(ctx context.Context, params *dto.CheckTagSlugExistsParams) (bool, error) {
	res, err := r.q.CheckTagSlugExists(ctx, r.mapper.ToCheckTagSlugExistsParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return false, dbError
	}

	return res, nil
}

func (r *repository) UpdateTag(ctx context.Context, params *dto.UpdateTagParams) (*dto.UpdateTagResult, error) {
	res, err := r.q.UpdateTag(ctx, r.mapper.ToUpdateTagParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrTagNotFound
		}
		if errors.Is(dbError, db.ErrUniqueViolation) {
			return nil, ErrTagSlugAlreadyExists
		}
		return nil, dbError
	}

	return r.mapper.ToUpdateTagResult(res), nil
}

func (r *repository) DeleteTag(ctx context.Context, params *dto.DeleteTagParams) error {
	_, err := r.q.GetTagById(ctx, r.mapper.ToGetTagByIdParams(&dto.GetTagByIdParams{
		TagId: params.TagId,
	}))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return ErrTagNotFound
		}
		return dbError
	}

	return db.HandleDBError(r.q.DeleteTag(ctx, r.mapper.ToDeleteTagParams(params)))
}

func (r *repository) AddProductTag(ctx context.Context, params *dto.AddProductTagParams) error {
	if dbError := db.HandleDBError(r.q.AddProductTag(ctx, r.mapper.ToAddProductTagParams(params))); dbError != nil {
		if errors.Is(dbError, db.ErrUniqueViolation) {
			return nil
		}
		return dbError
	}

	return nil
}

func (r *repository) RemoveProductTag(ctx context.Context, params *dto.RemoveProductTagParams) error {
	return db.HandleDBError(r.q.RemoveProductTag(ctx, r.mapper.ToRemoveProductTagParams(params)))
}

func (r *repository) CheckProductTagExists(ctx context.Context, params *dto.CheckProductTagExistsParams) (bool, error) {
	res, err := r.q.CheckProductTagExists(ctx, r.mapper.ToCheckProductTagExistsParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return false, dbError
	}

	return res, nil
}

func (r *repository) ListTagsByProductId(ctx context.Context, params *dto.ListTagsByProductIdParams) ([]*dto.ListTagsByProductIdResult, error) {
	rows, err := r.q.ListTagsByProductId(ctx, r.mapper.ToListTagsByProductIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	results := r.mapper.ToListTagsByProductIdResult(rows)
	if results == nil {
		return []*dto.ListTagsByProductIdResult{}, nil
	}

	return results, nil
}
