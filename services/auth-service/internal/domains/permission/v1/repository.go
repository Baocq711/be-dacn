package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/auth-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/auth-service/internal/domains/permission/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/db"
	"github.com/google/uuid"
)

type Repository interface {
	CountPermissions(context.Context, *dto.CountPermissionsParams) (int64, error)
	CreatePermission(context.Context, *dto.CreatePermissionParams) (*dto.CreatePermissionResult, error)
	GetPermissionById(context.Context, *dto.GetPermissionByIdParams) (*dto.GetPermissionByIdResult, error)
	GetPermissionsByCodes(context.Context, *dto.GetPermissionsByCodesParams) ([]*dto.GetPermissionsByCodesResult, error)
	ListPermissions(context.Context, *dto.ListPermissionsParams) ([]*dto.ListPermissionsResult, error)
	ListRoleIdsByPermissionId(context.Context, *dto.ListRoleIdsByPermissionIdParams) ([]uuid.UUID, error)
	RestorePermission(context.Context, *dto.RestorePermissionParams) (*dto.RestorePermissionResult, error)
	SoftDeletePermission(context.Context, *dto.SoftDeletePermissionParams) (int64, error)
	UpdatePermission(context.Context, *dto.UpdatePermissionParams) (*dto.UpdatePermissionResult, error)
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

func (r *repository) CountPermissions(ctx context.Context, params *dto.CountPermissionsParams) (int64, error) {
	count, err := r.q.CountPermissions(ctx, r.mapper.ToCountPermissionsParams(params))
	return count, db.HandleDBError(err)
}

func (r *repository) CreatePermission(ctx context.Context, params *dto.CreatePermissionParams) (*dto.CreatePermissionResult, error) {
	row, err := r.q.CreatePermission(ctx, r.mapper.ToCreatePermissionParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrUniqueViolation) {
			return nil, ErrPermissionCodeAlreadyExists
		}
		return nil, dbError
	}

	return r.mapper.ToCreatePermissionResult(row), nil
}

func (r *repository) GetPermissionById(ctx context.Context, params *dto.GetPermissionByIdParams) (*dto.GetPermissionByIdResult, error) {
	row, err := r.q.GetPermissionById(ctx, r.mapper.ToGetPermissionByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrPermissionNotFound
		}
		return nil, dbError
	}

	return r.mapper.ToGetPermissionByIdResult(row), nil
}

func (r *repository) GetPermissionsByCodes(ctx context.Context, params *dto.GetPermissionsByCodesParams) ([]*dto.GetPermissionsByCodesResult, error) {
	rows, err := r.q.GetPermissionsByCodes(ctx, r.mapper.ToGetPermissionsByCodesParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	results := r.mapper.ToGetPermissionsByCodesResult(rows)
	if results == nil {
		return []*dto.GetPermissionsByCodesResult{}, nil
	}

	return results, nil
}

func (r *repository) ListPermissions(ctx context.Context, params *dto.ListPermissionsParams) ([]*dto.ListPermissionsResult, error) {
	rows, err := r.q.ListPermissions(ctx, r.mapper.ToListPermissionsParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	results := r.mapper.ToListPermissionsResult(rows)
	if results == nil {
		return []*dto.ListPermissionsResult{}, nil
	}

	return results, nil
}

func (r *repository) RestorePermission(ctx context.Context, params *dto.RestorePermissionParams) (*dto.RestorePermissionResult, error) {
	row, err := r.q.RestorePermission(ctx, r.mapper.ToRestorePermissionParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrPermissionNotFound
		}
		if errors.Is(dbError, db.ErrUniqueViolation) {
			return nil, ErrPermissionCodeAlreadyExists
		}
		return nil, dbError
	}

	return r.mapper.ToRestorePermissionResult(row), nil
}

func (r *repository) SoftDeletePermission(ctx context.Context, params *dto.SoftDeletePermissionParams) (int64, error) {
	rows, err := r.q.SoftDeletePermission(ctx, r.mapper.ToSoftDeletePermissionParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return 0, dbError
	}
	if rows == 0 {
		return 0, ErrPermissionNotFound
	}

	return rows, nil
}

func (r *repository) UpdatePermission(ctx context.Context, params *dto.UpdatePermissionParams) (*dto.UpdatePermissionResult, error) {
	row, err := r.q.UpdatePermission(ctx, r.mapper.ToUpdatePermissionParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrPermissionNotFound
		}
		if errors.Is(dbError, db.ErrUniqueViolation) {
			return nil, ErrPermissionCodeAlreadyExists
		}
		return nil, dbError
	}

	return r.mapper.ToUpdatePermissionResult(row), nil
}

func (r *repository) ListRoleIdsByPermissionId(ctx context.Context, params *dto.ListRoleIdsByPermissionIdParams) ([]uuid.UUID, error) {
	rows, err := r.q.ListRoleIdsByPermissionId(ctx, &sqlc.ListRoleIdsByPermissionIdParams{
		PermissionId: params.PermissionId,
	})
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}
	if rows == nil {
		return []uuid.UUID{}, nil
	}
	return rows, nil
}
