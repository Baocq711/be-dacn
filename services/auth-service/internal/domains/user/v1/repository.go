package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/auth-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/auth-service/internal/domains/user/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/db"
)

type Repository interface {
	CheckUserExistsByEmail(context.Context, *dto.CheckUserExistsByEmailParams) (bool, error)
	CreateUser(context.Context, *dto.CreateUserParams) (*dto.CreateUserResult, error)
	GetUserById(context.Context, *dto.GetUserByIdParams) (*dto.GetUserByIdResult, error)
	UpdateUserAvatar(context.Context, *dto.UpdateUserAvatarParams) (*dto.UpdateUserAvatarResult, error)
	UpdateUserById(context.Context, *dto.UpdateUserByIdParams) (*dto.UpdateUserByIdResult, error)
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
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToGetUserByIdResult(res), nil
}

func (r *repository) UpdateUserAvatar(ctx context.Context, params *dto.UpdateUserAvatarParams) (*dto.UpdateUserAvatarResult, error) {
	avatarUrl, err := r.q.UpdateUserAvatar(ctx, r.mapper.ToUpdateUserAvatarParams(params))
	if err != nil {
		if dbError := db.HandleDBError(err); dbError != nil {
			if errors.Is(dbError, db.ErrNotFound) {
				return nil, ErrUserNotFound
			}
			return nil, dbError
		}
	}
	return &dto.UpdateUserAvatarResult{
		AvatarUrl: avatarUrl,
	}, nil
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
