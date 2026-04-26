package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/auth-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/auth-service/internal/domains/auth/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/db"
)

type Repository interface {
	CreateAuth(context.Context, *dto.CreateAuthParams) (*dto.CreateAuthResult, error)
	CreateAuthForExistingUser(context.Context, *dto.CreateAuthForExistingUserParams) (*dto.CreateAuthForExistingUserResult, error)
	CreateOtp(context.Context, *dto.CreateOtpParams) error
	CreateRefreshToken(context.Context, *dto.CreateRefreshTokenParams) (*dto.CreateRefreshTokenResult, error)
	DeleteAllByAuthId(context.Context, *dto.DeleteAllByAuthIdParams) (int64, error)
	DeleteExpiredOtps(context.Context) error
	DeleteExpiredRefreshTokens(context.Context) (int64, error)
	DeleteOtpByEmailAndType(context.Context, *dto.DeleteOtpByEmailAndTypeParams) (int64, error)
	DeleteOtpById(context.Context, *dto.DeleteOtpByIdParams) (int64, error)
	DeleteRefreshTokenById(context.Context, *dto.DeleteRefreshTokenByIdParams) (*dto.DeleteRefreshTokenByIdResult, error)
	FindRefreshTokenById(context.Context, *dto.FindRefreshTokenByIdParams) (*dto.FindRefreshTokenByIdResult, error)
	GetAuthByEmail(context.Context, *dto.GetAuthByEmailParams) (*dto.GetAuthByEmailResult, error)
	GetAuthById(context.Context, *dto.GetAuthByIdParams) (*dto.GetAuthByIdResult, error)
	GetAuthByProviderId(context.Context, *dto.GetAuthByProviderIdParams) (*dto.GetAuthByProviderIdResult, error)
	GetOtpByEmailAndType(context.Context, *dto.GetOtpByEmailAndTypeParams) (*dto.GetOtpByEmailAndTypeResult, error)
	GetPasswordHashByUserId(context.Context, *dto.GetPasswordHashByUserIdParams) (*dto.GetPasswordHashByUserIdResult, error)
	GetUserIdByEmail(context.Context, *dto.GetUserIdByEmailParams) (*dto.GetUserIdByEmailResult, error)
	UpdateFailedAttemptsOtpById(context.Context, *dto.UpdateFailedAttemptsOtpByIdParams) (int64, error)
	UpdatePasswordHash(context.Context, *dto.UpdatePasswordHashParams) error
	UpdateProviderRefreshTokenById(context.Context, *dto.UpdateProviderRefreshTokenByIdParams) error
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

func (r *repository) CreateAuth(ctx context.Context, params *dto.CreateAuthParams) (*dto.CreateAuthResult, error) {
	res, err := r.q.CreateAuth(ctx, r.mapper.ToCreateAuthParams(params))
	if err != nil {
		if dbError := db.HandleDBError(err); dbError != nil {
			if errors.Is(dbError, db.ErrUniqueViolation) {
				return nil, ErrAuthAlreadyExists
			}
			return nil, dbError
		}
	}
	return &dto.CreateAuthResult{
		AuthId: res,
	}, nil
}

func (r *repository) CreateOtp(ctx context.Context, params *dto.CreateOtpParams) error {
	return db.HandleDBError(r.q.CreateOtp(ctx, r.mapper.ToCreateOtpParams(params)))
}

func (r *repository) CreateRefreshToken(ctx context.Context, params *dto.CreateRefreshTokenParams) (*dto.CreateRefreshTokenResult, error) {
	res, err := r.q.CreateRefreshToken(ctx, r.mapper.ToCreateRefreshTokenParams(params))
	if err != nil {
		return nil, db.HandleDBError(err)
	}
	return r.mapper.ToCreateRefreshTokenResult(res), nil
}

func (r *repository) DeleteAllByAuthId(ctx context.Context, params *dto.DeleteAllByAuthIdParams) (int64, error) {
	res, err := r.q.DeleteAllByAuthId(ctx, r.mapper.ToDeleteAllByAuthIdParams(params))
	return res, db.HandleDBError(err)
}

func (r *repository) DeleteExpiredOtps(ctx context.Context) error {
	return db.HandleDBError(r.q.DeleteExpiredOtps(ctx))
}

func (r *repository) DeleteExpiredRefreshTokens(ctx context.Context) (int64, error) {
	res, err := r.q.DeleteExpiredRefreshTokens(ctx)
	return res, db.HandleDBError(err)
}

func (r *repository) DeleteOtpByEmailAndType(ctx context.Context, params *dto.DeleteOtpByEmailAndTypeParams) (int64, error) {
	res, err := r.q.DeleteOtpByEmailAndType(ctx, r.mapper.ToDeleteOtpByEmailAndTypeParams(params))
	return res, db.HandleDBError(err)
}

func (r *repository) DeleteOtpById(ctx context.Context, params *dto.DeleteOtpByIdParams) (int64, error) {
	res, err := r.q.DeleteOtpById(ctx, r.mapper.ToDeleteOtpByIdParams(params))
	return res, db.HandleDBError(err)
}

func (r *repository) DeleteRefreshTokenById(ctx context.Context, params *dto.DeleteRefreshTokenByIdParams) (*dto.DeleteRefreshTokenByIdResult, error) {
	res, err := r.q.DeleteRefreshTokenById(ctx, r.mapper.ToDeleteRefreshTokenByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrRefreshTokenNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToDeleteRefreshTokenByIdResult(res), nil
}

func (r *repository) FindRefreshTokenById(ctx context.Context, params *dto.FindRefreshTokenByIdParams) (*dto.FindRefreshTokenByIdResult, error) {
	res, err := r.q.FindRefreshTokenById(ctx, r.mapper.ToFindRefreshTokenByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrRefreshTokenNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToFindRefreshTokenByIdResult(res), nil
}

func (r *repository) GetAuthByEmail(ctx context.Context, params *dto.GetAuthByEmailParams) (*dto.GetAuthByEmailResult, error) {
	res, err := r.q.GetAuthByEmail(ctx, r.mapper.ToGetAuthByEmailParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrAuthNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToGetAuthByEmailResult(res), nil
}

func (r *repository) GetAuthById(ctx context.Context, params *dto.GetAuthByIdParams) (*dto.GetAuthByIdResult, error) {
	res, err := r.q.GetAuthById(ctx, r.mapper.ToGetAuthByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrAuthNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToGetAuthByIdResult(res), nil
}

func (r *repository) GetOtpByEmailAndType(ctx context.Context, params *dto.GetOtpByEmailAndTypeParams) (*dto.GetOtpByEmailAndTypeResult, error) {
	res, err := r.q.GetOtpByEmailAndType(ctx, r.mapper.ToGetOtpByEmailAndTypeParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrOtpNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToGetOtpByEmailAndTypeResult(res), nil
}

func (r *repository) GetPasswordHashByUserId(ctx context.Context, params *dto.GetPasswordHashByUserIdParams) (*dto.GetPasswordHashByUserIdResult, error) {
	res, err := r.q.GetPasswordHashByUserId(ctx, r.mapper.ToGetPasswordHashByUserIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrAuthNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToGetPasswordHashByUserIdResult(res), nil
}

func (r *repository) UpdateFailedAttemptsOtpById(ctx context.Context, params *dto.UpdateFailedAttemptsOtpByIdParams) (int64, error) {
	res, err := r.q.UpdateFailedAttemptsOtpById(ctx, r.mapper.ToUpdateFailedAttemptsOtpByIdParams(params))
	return res, db.HandleDBError(err)
}

func (r *repository) UpdatePasswordHash(ctx context.Context, params *dto.UpdatePasswordHashParams) error {
	err := r.q.UpdatePasswordHash(ctx, r.mapper.ToUpdatePasswordHashParams(params))
	return db.HandleDBError(err)
}

func (r *repository) GetAuthByProviderId(ctx context.Context, params *dto.GetAuthByProviderIdParams) (*dto.GetAuthByProviderIdResult, error) {
	res, err := r.q.GetAuthByProviderId(ctx, r.mapper.ToGetAuthByProviderIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrAuthNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToGetAuthByProviderIdResult(res), nil
}

func (r *repository) CreateAuthForExistingUser(ctx context.Context, params *dto.CreateAuthForExistingUserParams) (*dto.CreateAuthForExistingUserResult, error) {
	authId, err := r.q.CreateAuthForExistingUser(ctx, r.mapper.ToCreateAuthForExistingUserParams(params))
	if err != nil {
		if dbError := db.HandleDBError(err); dbError != nil {
			if errors.Is(dbError, db.ErrUniqueViolation) {
				return nil, ErrAuthAlreadyExists
			}
			return nil, dbError
		}
	}
	return &dto.CreateAuthForExistingUserResult{AuthId: authId}, nil
}

func (r *repository) UpdateProviderRefreshTokenById(ctx context.Context, params *dto.UpdateProviderRefreshTokenByIdParams) error {
	err := r.q.UpdateProviderRefreshTokenById(ctx, r.mapper.ToUpdateProviderRefreshTokenByIdParams(params))
	return db.HandleDBError(err)
}

func (r *repository) GetUserIdByEmail(ctx context.Context, params *dto.GetUserIdByEmailParams) (*dto.GetUserIdByEmailResult, error) {
	res, err := r.q.GetUserIdByEmail(ctx, r.mapper.ToGetUserIdByEmailParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToGetUserIdByEmailResult(res), nil
}
