package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/auth-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/auth-service/internal/domains/role/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/db"
)

type Repository interface {
	AssignUserRole(context.Context, *dto.AssignUserRoleParams) (*dto.AssignUserRoleResult, error)
	CountActiveSuperAdmins(context.Context) (int64, error)
	CountListUsersByRole(context.Context, *dto.CountListUsersByRoleParams) (int64, error)
	CountRoles(context.Context, *dto.CountRolesParams) (int64, error)
	CountUsersByRoleId(context.Context, *dto.CountUsersByRoleIdParams) (int64, error)
	CreateRole(context.Context, *dto.CreateRoleParams) (*dto.CreateRoleResult, error)
	GetRoleByCode(context.Context, *dto.GetRoleByCodeParams) (*dto.GetRoleByCodeResult, error)
	GetRoleById(context.Context, *dto.GetRoleByIdParams) (*dto.GetRoleByIdResult, error)
	GetUserRole(context.Context, *dto.GetUserRoleParams) (*dto.GetUserRoleResult, error)
	ListRoles(context.Context, *dto.ListRolesParams) ([]*dto.ListRolesResult, error)
	ListUsersByRole(context.Context, *dto.ListUsersByRoleParams) ([]*dto.ListUsersByRoleResult, error)
	RestoreRole(context.Context, *dto.RestoreRoleParams) (*dto.RestoreRoleResult, error)
	SoftDeleteRole(context.Context, *dto.SoftDeleteRoleParams) (int64, error)
	UpdateRole(context.Context, *dto.UpdateRoleParams) (*dto.UpdateRoleResult, error)

	AddRolePermissions(context.Context, []*dto.AddRolePermissionsParams) ([]*dto.AddRolePermissionsParams, error)
	CountRolePermissionsByCodes(context.Context, *dto.CountRolePermissionsByCodesParams) (int64, error)
	DeleteRolePermissionsByPermissionId(context.Context, *dto.DeleteRolePermissionsByPermissionIdParams) (int64, error)
	DeleteRolePermissionsByRoleId(context.Context, *dto.DeleteRolePermissionsByRoleIdParams) (int64, error)
	ListPermissionCodesByRoleId(context.Context, *dto.ListPermissionCodesByRoleIdParams) ([]*string, error)
	ListPermissionsByRoleId(context.Context, *dto.ListPermissionsByRoleIdParams) ([]*dto.ListPermissionsByRoleIdResult, error)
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

func (r *repository) AssignUserRole(ctx context.Context, params *dto.AssignUserRoleParams) (*dto.AssignUserRoleResult, error) {
	row, err := r.q.AssignUserRole(ctx, r.mapper.ToAssignUserRoleParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, dbError
	}

	return r.mapper.ToAssignUserRoleResult(row), nil
}

func (r *repository) CountActiveSuperAdmins(ctx context.Context) (int64, error) {
	count, err := r.q.CountActiveSuperAdmins(ctx)
	return count, db.HandleDBError(err)
}

func (r *repository) CountListUsersByRole(ctx context.Context, params *dto.CountListUsersByRoleParams) (int64, error) {
	count, err := r.q.CountListUsersByRole(ctx, r.mapper.ToCountListUsersByRoleParams(params))
	return count, db.HandleDBError(err)
}

func (r *repository) CountRoles(ctx context.Context, params *dto.CountRolesParams) (int64, error) {
	count, err := r.q.CountRoles(ctx, r.mapper.ToCountRolesParams(params))
	return count, db.HandleDBError(err)
}

func (r *repository) CountUsersByRoleId(ctx context.Context, params *dto.CountUsersByRoleIdParams) (int64, error) {
	count, err := r.q.CountUsersByRoleId(ctx, r.mapper.ToCountUsersByRoleIdParams(params))
	return count, db.HandleDBError(err)
}

func (r *repository) CreateRole(ctx context.Context, params *dto.CreateRoleParams) (*dto.CreateRoleResult, error) {
	row, err := r.q.CreateRole(ctx, r.mapper.ToCreateRoleParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrUniqueViolation) {
			return nil, ErrRoleCodeAlreadyExists
		}
		return nil, dbError
	}

	return r.mapper.ToCreateRoleResult(row), nil
}

func (r *repository) GetRoleByCode(ctx context.Context, params *dto.GetRoleByCodeParams) (*dto.GetRoleByCodeResult, error) {
	row, err := r.q.GetRoleByCode(ctx, r.mapper.ToGetRoleByCodeParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrRoleNotFound
		}
		return nil, dbError
	}

	return r.mapper.ToGetRoleByCodeResult(row), nil
}

func (r *repository) GetRoleById(ctx context.Context, params *dto.GetRoleByIdParams) (*dto.GetRoleByIdResult, error) {
	row, err := r.q.GetRoleById(ctx, r.mapper.ToGetRoleByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrRoleNotFound
		}
		return nil, dbError
	}

	return r.mapper.ToGetRoleByIdResult(row), nil
}

func (r *repository) GetUserRole(ctx context.Context, params *dto.GetUserRoleParams) (*dto.GetUserRoleResult, error) {
	row, err := r.q.GetUserRole(ctx, r.mapper.ToGetUserRoleParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, dbError
	}

	return r.mapper.ToGetUserRoleResult(row), nil
}

func (r *repository) ListRoles(ctx context.Context, params *dto.ListRolesParams) ([]*dto.ListRolesResult, error) {
	rows, err := r.q.ListRoles(ctx, r.mapper.ToListRolesParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	results := r.mapper.ToListRolesResult(rows)
	if results == nil {
		return []*dto.ListRolesResult{}, nil
	}

	return results, nil
}

func (r *repository) ListUsersByRole(ctx context.Context, params *dto.ListUsersByRoleParams) ([]*dto.ListUsersByRoleResult, error) {
	rows, err := r.q.ListUsersByRole(ctx, r.mapper.ToListUsersByRoleParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	results := r.mapper.ToListUsersByRoleResult(rows)
	if results == nil {
		return []*dto.ListUsersByRoleResult{}, nil
	}

	return results, nil
}

func (r *repository) RestoreRole(ctx context.Context, params *dto.RestoreRoleParams) (*dto.RestoreRoleResult, error) {
	row, err := r.q.RestoreRole(ctx, r.mapper.ToRestoreRoleParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrRoleNotFound
		}
		if errors.Is(dbError, db.ErrUniqueViolation) {
			return nil, ErrRoleCodeAlreadyExists
		}
		return nil, dbError
	}

	return r.mapper.ToRestoreRoleResult(row), nil
}

func (r *repository) SoftDeleteRole(ctx context.Context, params *dto.SoftDeleteRoleParams) (int64, error) {
	rows, err := r.q.SoftDeleteRole(ctx, r.mapper.ToSoftDeleteRoleParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return 0, dbError
	}
	if rows == 0 {
		return 0, ErrRoleNotFound
	}

	return rows, nil
}

func (r *repository) UpdateRole(ctx context.Context, params *dto.UpdateRoleParams) (*dto.UpdateRoleResult, error) {
	row, err := r.q.UpdateRole(ctx, r.mapper.ToUpdateRoleParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrRoleNotFound
		}
		if errors.Is(dbError, db.ErrUniqueViolation) {
			return nil, ErrRoleCodeAlreadyExists
		}
		return nil, dbError
	}

	return r.mapper.ToUpdateRoleResult(row), nil
}

func (r *repository) AddRolePermissions(ctx context.Context, params []*dto.AddRolePermissionsParams) ([]*dto.AddRolePermissionsParams, error) {
	if len(params) == 0 {
		return []*dto.AddRolePermissionsParams{}, nil
	}

	batch := r.q.AddRolePermissions(ctx, r.mapper.ToAddRolePermissionsParams(params))

	var err error
	defer func() {
		if cause := batch.Close(); cause != nil {
			err = errors.Join(cause, err)
		}
	}()

	rows := make([]*sqlc.AddRolePermissionsRow, 0, len(params))

	batch.QueryRow(func(i int, row *sqlc.AddRolePermissionsRow, batchErr error) {
		if batchErr != nil {
			err = errors.Join(err, batchErr)
			return
		}

		rows = append(rows, row)
	})

	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrForeignKeyViolation) {
			return nil, ErrRoleNotFound
		}
		if errors.Is(dbError, db.ErrUniqueViolation) {
			return nil, db.ErrUniqueViolation
		}
		return nil, dbError
	}

	results := make([]*dto.AddRolePermissionsParams, 0, len(rows))
	for _, row := range rows {
		results = append(results, &dto.AddRolePermissionsParams{
			RoleId:       row.RoleId,
			PermissionId: row.PermissionId,
		})
	}

	return results, nil
}

func (r *repository) CountRolePermissionsByCodes(ctx context.Context, params *dto.CountRolePermissionsByCodesParams) (int64, error) {
	count, err := r.q.CountRolePermissionsByCodes(ctx, r.mapper.ToCountRolePermissionsByCodesParams(params))
	return count, db.HandleDBError(err)
}

func (r *repository) DeleteRolePermissionsByPermissionId(ctx context.Context, params *dto.DeleteRolePermissionsByPermissionIdParams) (int64, error) {
	rows, err := r.q.DeleteRolePermissionsByPermissionId(ctx, r.mapper.ToDeleteRolePermissionsByPermissionIdParams(params))
	return rows, db.HandleDBError(err)
}

func (r *repository) DeleteRolePermissionsByRoleId(ctx context.Context, params *dto.DeleteRolePermissionsByRoleIdParams) (int64, error) {
	rows, err := r.q.DeleteRolePermissionsByRoleId(ctx, r.mapper.ToDeleteRolePermissionsByRoleIdParams(params))
	return rows, db.HandleDBError(err)
}

func (r *repository) ListPermissionCodesByRoleId(ctx context.Context, params *dto.ListPermissionCodesByRoleIdParams) ([]*string, error) {
	codes, err := r.q.ListPermissionCodesByRoleId(ctx, r.mapper.ToListPermissionCodesByRoleIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}
	if codes == nil {
		return []*string{}, nil
	}

	return codes, nil
}

func (r *repository) ListPermissionsByRoleId(ctx context.Context, params *dto.ListPermissionsByRoleIdParams) ([]*dto.ListPermissionsByRoleIdResult, error) {
	rows, err := r.q.ListPermissionsByRoleId(ctx, r.mapper.ToListPermissionsByRoleIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	results := r.mapper.ToListPermissionsByRoleIdResult(rows)
	if results == nil {
		return []*dto.ListPermissionsByRoleIdResult{}, nil
	}

	return results, nil
}
