package v1

import (
	"context"
	"errors"
	"fmt"

	"github.com/Baocq711/be-dacn/auth-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/auth-service/internal/domains/user/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/db"
	"github.com/google/uuid"
)

type Repository interface {
	CheckUserExistsByEmail(context.Context, *dto.CheckUserExistsByEmailParams) (bool, error)
	CreateUser(context.Context, *dto.CreateUserParams) (*dto.CreateUserResult, error)
	GetUserById(context.Context, *dto.GetUserByIdParams) (*dto.GetUserByIdResult, error)
	ListPermissionCodesByRoleId(context.Context, uuid.UUID) ([]*string, error)
	UpdateUserAvatar(context.Context, *dto.UpdateUserAvatarParams) (*string, error)
	UpdateUserById(context.Context, *dto.UpdateUserByIdParams) (*dto.UpdateUserByIdResult, error)
	ListUsers(context.Context, *dto.ListUsersParams) ([]*dto.AdminUserResult, error)
	CountUsers(context.Context, *dto.CountUsersParams) (int64, error)
	AdminUpdateUserById(context.Context, *dto.AdminUpdateUserByIdParams) (*dto.AdminUpdateUserByIdResult, error)
	SoftDeleteUser(context.Context, *dto.SoftDeleteUserParams) error
	AdminCreateUser(context.Context, *dto.AdminCreateUserParams) (*dto.AdminCreateUserResult, error)
	GetRoleNameCodeById(context.Context, uuid.UUID) (code, name string, err error)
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

func (r *repository) CheckUserExistsByEmail(ctx context.Context, params *dto.CheckUserExistsByEmailParams) (bool, error) {
	exists, err := r.q.CheckUserExistsByEmail(ctx, r.mapper.ToCheckUserExistsByEmailParams(params))
	return exists, db.HandleDBError(err)
}

func (r *repository) CreateUser(ctx context.Context, params *dto.CreateUserParams) (*dto.CreateUserResult, error) {
	res, err := r.q.CreateUser(ctx, r.mapper.ToCreateUserParams(params))
	if err != nil {
		if dbError := db.HandleDBError(err); dbError != nil {
			if errors.Is(dbError, db.ErrUniqueViolation) {
				return nil, ErrEmailAlreadyExists
			}
			return nil, dbError
		}
	}
	return &dto.CreateUserResult{
		UserId: res.UserId,
		RoleId: res.RoleId,
	}, nil
}

func (r *repository) GetUserById(ctx context.Context, params *dto.GetUserByIdParams) (*dto.GetUserByIdResult, error) {
	res, err := r.q.GetUserById(ctx, r.mapper.ToGetUserByIdParams(params))
	fmt.Printf("%+v\n", res)
	fmt.Printf("%+v\n", r.mapper.ToGetUserByIdResult(res))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToGetUserByIdResult(res), nil
}

func (r *repository) UpdateUserAvatar(ctx context.Context, params *dto.UpdateUserAvatarParams) (*string, error) {
	avatarUrl, err := r.q.UpdateUserAvatar(ctx, r.mapper.ToUpdateUserAvatarParams(params))
	if err != nil {
		if dbError := db.HandleDBError(err); dbError != nil {
			if errors.Is(dbError, db.ErrNotFound) {
				return nil, ErrUserNotFound
			}
			return nil, dbError
		}
	}
	return avatarUrl, nil
}

func (r *repository) UpdateUserById(ctx context.Context, params *dto.UpdateUserByIdParams) (*dto.UpdateUserByIdResult, error) {
	res, err := r.q.UpdateUserById(ctx, r.mapper.ToUpdateUserByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToUpdateUserByIdResult(res), nil
}

func (r *repository) ListPermissionCodesByRoleId(ctx context.Context, roleId uuid.UUID) ([]*string, error) {
	codes, err := r.q.ListPermissionCodesByRoleId(ctx, &sqlc.ListPermissionCodesByRoleIdParams{RoleId: roleId})
	return codes, db.HandleDBError(err)
}

func (r *repository) ListUsers(ctx context.Context, params *dto.ListUsersParams) ([]*dto.AdminUserResult, error) {
	rows, err := r.q.ListUsers(ctx, r.mapper.ToListUsersParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}
	results := make([]*dto.AdminUserResult, len(rows))
	for i, row := range rows {
		results[i] = r.mapper.ToAdminUserResult(row)
	}
	return results, nil
}

func (r *repository) CountUsers(ctx context.Context, params *dto.CountUsersParams) (int64, error) {
	count, err := r.q.CountUsers(ctx, r.mapper.ToCountUsersParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return 0, dbError
	}
	return count, nil
}

func (r *repository) AdminUpdateUserById(ctx context.Context, params *dto.AdminUpdateUserByIdParams) (*dto.AdminUpdateUserByIdResult, error) {
	res, err := r.q.AdminUpdateUserById(ctx, r.mapper.ToAdminUpdateUserByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToAdminUpdateUserByIdResult(res), nil
}

func (r *repository) SoftDeleteUser(ctx context.Context, params *dto.SoftDeleteUserParams) error {
	err := r.q.SoftDeleteUser(ctx, r.mapper.ToSoftDeleteUserParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return ErrUserNotFound
		}
		return dbError
	}
	return nil
}

func (r *repository) AdminCreateUser(ctx context.Context, params *dto.AdminCreateUserParams) (*dto.AdminCreateUserResult, error) {
	row, err := r.q.AdminCreateUser(ctx, r.mapper.ToAdminCreateUserParams(params))
	if err != nil {
		if dbError := db.HandleDBError(err); dbError != nil {
			if errors.Is(dbError, db.ErrUniqueViolation) {
				return nil, ErrEmailAlreadyExists
			}
			return nil, dbError
		}
	}

	result := r.mapper.ToAdminCreateUserResult(row)

	code, name, err := r.GetRoleNameCodeById(ctx, result.RoleId)
	if err != nil {
		return nil, err
	}
	result.RoleCode = code
	result.RoleName = name

	return result, nil
}

func (r *repository) GetRoleNameCodeById(ctx context.Context, roleId uuid.UUID) (string, string, error) {
	row, err := r.q.GetRoleNameCodeById(ctx, r.mapper.ToGetRoleNameCodeByIdParams(&dto.GetRoleNameCodeByIdParams{RoleId: roleId}))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return "", "", ErrUserNotFound
		}
		return "", "", dbError
	}
	return row.Code, row.Name, nil
}
