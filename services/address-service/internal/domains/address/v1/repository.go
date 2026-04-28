package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/address-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/address-service/internal/domains/address/v1/dto"
	dberrors "github.com/Baocq711/be-dacn/shared/pkg/errors/db"
)

type Repository interface {
	GetAllProvinces(context.Context) ([]*dto.ProvinceResult, error)
	GetDistrictsByProvinceCode(context.Context, *dto.GetDistrictsByProvinceCodeParams) ([]*dto.DistrictResult, error)
	GetWardsByDistrictCode(context.Context, *dto.GetWardsByDistrictCodeParams) ([]*dto.WardResult, error)
	GetProviderLocationCode(context.Context, *dto.GetProviderLocationCodeParams) (string, error)
	ListAddressesByUserId(context.Context, *dto.ListAddressesByUserIdParams) ([]*dto.ListAddressesByUserIdResult, error)
	GetAddressByIdAndUserId(context.Context, *dto.GetAddressByIdAndUserIdParams) (*dto.GetAddressResult, error)
	ClearDefaultShippingAddress(context.Context, *dto.ClearDefaultShippingAddressParams) error
	ClearDefaultBillingAddress(context.Context, *dto.ClearDefaultBillingAddressParams) error
	CreateAddress(context.Context, *dto.CreateAddressParams) (*dto.CreateAddressResult, error)
	UpdateAddress(context.Context, *dto.UpdateAddressParams) (*dto.UpdateAddressResult, error)
	DeleteAddress(context.Context, *dto.DeleteAddressParams) error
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

func (r *repository) GetAllProvinces(ctx context.Context) ([]*dto.ProvinceResult, error) {
	res, err := r.q.GetAllProvinces(ctx)
	if dbError := dberrors.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	results := r.mapper.ToProvinceResults(res)
	if results == nil {
		return []*dto.ProvinceResult{}, nil
	}
	return results, nil
}

func (r *repository) GetDistrictsByProvinceCode(ctx context.Context, params *dto.GetDistrictsByProvinceCodeParams) ([]*dto.DistrictResult, error) {
	res, err := r.q.GetDistrictsByProvinceCode(ctx, r.mapper.ToGetDistrictsByProvinceCodeParams(params))
	if dbError := dberrors.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	results := r.mapper.ToDistrictResults(res)
	if results == nil {
		return []*dto.DistrictResult{}, nil
	}
	return results, nil
}

func (r *repository) GetWardsByDistrictCode(ctx context.Context, params *dto.GetWardsByDistrictCodeParams) ([]*dto.WardResult, error) {
	res, err := r.q.GetWardsByDistrictCode(ctx, r.mapper.ToGetWardsByDistrictCodeParams(params))
	if dbError := dberrors.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	results := r.mapper.ToWardResults(res)
	if results == nil {
		return []*dto.WardResult{}, nil
	}
	return results, nil
}

func (r *repository) GetProviderLocationCode(ctx context.Context, params *dto.GetProviderLocationCodeParams) (string, error) {
	res, err := r.q.GetProviderLocationCode(ctx, r.mapper.ToGetProviderLocationCodeParams(params))
	if dbError := dberrors.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, dberrors.ErrNotFound) {
			return "", ErrProviderLocationCodeNotFound
		}
		return "", dbError
	}
	return res, nil
}

func (r *repository) ListAddressesByUserId(ctx context.Context, params *dto.ListAddressesByUserIdParams) ([]*dto.ListAddressesByUserIdResult, error) {
	res, err := r.q.ListAddressesByUserId(ctx, r.mapper.ToListAddressesByUserIdParams(params))
	if dbError := dberrors.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	results := r.mapper.ToListAddressesByUserIdResults(res)
	if results == nil {
		return []*dto.ListAddressesByUserIdResult{}, nil
	}
	return results, nil
}

func (r *repository) GetAddressByIdAndUserId(ctx context.Context, params *dto.GetAddressByIdAndUserIdParams) (*dto.GetAddressResult, error) {
	res, err := r.q.GetAddressByIdAndUserId(ctx, r.mapper.ToGetAddressByIdAndUserIdParams(params))
	if dbError := dberrors.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, dberrors.ErrNotFound) {
			return nil, ErrAddressNotFound
		}
		return nil, dbError
	}
	return r.mapper.ToGetAddressByIdAndUserIdResult(res), nil
}

func (r *repository) ClearDefaultShippingAddress(ctx context.Context, params *dto.ClearDefaultShippingAddressParams) error {
	return dberrors.HandleDBError(r.q.ClearDefaultShippingAddress(ctx, r.mapper.ToClearDefaultShippingAddressParams(params)))
}

func (r *repository) ClearDefaultBillingAddress(ctx context.Context, params *dto.ClearDefaultBillingAddressParams) error {
	return dberrors.HandleDBError(r.q.ClearDefaultBillingAddress(ctx, r.mapper.ToClearDefaultBillingAddressParams(params)))
}

func (r *repository) CreateAddress(ctx context.Context, params *dto.CreateAddressParams) (*dto.CreateAddressResult, error) {
	res, err := r.q.CreateAddress(ctx, r.mapper.ToCreateAddressParams(params))
	if dbError := dberrors.HandleDBError(err); dbError != nil {
		return nil, r.mapWriteError(dbError)
	}
	return r.mapper.ToCreateAddressResult(res), nil
}

func (r *repository) UpdateAddress(ctx context.Context, params *dto.UpdateAddressParams) (*dto.UpdateAddressResult, error) {
	res, err := r.q.UpdateAddress(ctx, r.mapper.ToUpdateAddressParams(params))
	if dbError := dberrors.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, dberrors.ErrNotFound) {
			return nil, ErrAddressNotFound
		}
		return nil, r.mapWriteError(dbError)
	}
	return r.mapper.ToUpdateAddressResult(res), nil
}

func (r *repository) DeleteAddress(ctx context.Context, params *dto.DeleteAddressParams) error {
	rowsAffected, err := r.q.DeleteAddress(ctx, r.mapper.ToDeleteAddressParams(params))
	if dbError := dberrors.HandleDBError(err); dbError != nil {
		return dbError
	}
	if rowsAffected == 0 {
		return ErrAddressNotFound
	}
	return nil
}

func (r *repository) mapWriteError(err error) error {
	if errors.Is(err, dberrors.ErrForeignKeyViolation) || errors.Is(err, dberrors.ErrCheckViolation) {
		return ErrInvalidAddressLocation
	}
	if errors.Is(err, dberrors.ErrUniqueViolation) {
		return ErrDefaultAddressConflict
	}
	return err
}
