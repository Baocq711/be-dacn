package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/address-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/address-service/internal/domains/address/v1/dto"
	"github.com/Baocq711/be-dacn/address-service/internal/platform/db"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	"github.com/google/uuid"
)

type ServiceDeps struct {
	Repository       Repository
	RepositoryMapper dto.RepositoryMapper
	Tx               db.TxManager
	Grpc             *grpc.Error
}

type Service interface {
	GetAllProvinces(context.Context) (*dto.GetAllProvincesResponse, error)
	GetDistrictsByProvinceCode(context.Context, *dto.GetDistrictsByProvinceCodeInput) (*dto.GetDistrictsByProvinceCodeResponse, error)
	GetWardsByDistrictCode(context.Context, *dto.GetWardsByDistrictCodeInput) (*dto.GetWardsByDistrictCodeResponse, error)
	GetProviderLocationCode(context.Context, *dto.GetProviderLocationCodeInput) (*dto.GetProviderLocationCodeResponse, error)
	GetAddresses(context.Context, metadata.RequestMetadata) (*dto.GetAddressesResponse, error)
	GetAddressById(context.Context, *dto.GetAddressByIdInput, metadata.RequestMetadata) (*dto.GetAddressByIdResponse, error)
	CreateAddress(context.Context, *dto.CreateAddressInput, metadata.RequestMetadata) (*dto.CreateAddressResponse, error)
	UpdateAddress(context.Context, *dto.UpdateAddressInput, metadata.RequestMetadata) (*dto.UpdateAddressResponse, error)
	DeleteAddress(context.Context, *dto.DeleteAddressInput, metadata.RequestMetadata) error
}

type service struct {
	repository       Repository
	repositoryMapper dto.RepositoryMapper
	tx               db.TxManager
	grpc             *grpc.Error
}

func NewService(deps ServiceDeps) Service {
	return &service{
		repository:       deps.Repository,
		repositoryMapper: deps.RepositoryMapper,
		tx:               deps.Tx,
		grpc:             deps.Grpc,
	}
}

func (s *service) GetAllProvinces(ctx context.Context) (*dto.GetAllProvincesResponse, error) {
	results, err := s.repository.GetAllProvinces(ctx)
	if err != nil {
		return nil, s.mapError(err, "Lỗi khi lấy danh sách tỉnh/thành")
	}

	provinces := make([]*dto.Province, len(results))
	for i, result := range results {
		provinces[i] = &dto.Province{
			Code:     result.Code,
			Name:     result.Name,
			NameEn:   result.NameEn,
			FullName: result.FullName,
			CodeName: result.CodeName,
		}
	}

	return &dto.GetAllProvincesResponse{Provinces: provinces}, nil
}

func (s *service) GetDistrictsByProvinceCode(ctx context.Context, input *dto.GetDistrictsByProvinceCodeInput) (*dto.GetDistrictsByProvinceCodeResponse, error) {
	results, err := s.repository.GetDistrictsByProvinceCode(ctx, &dto.GetDistrictsByProvinceCodeParams{
		ProvinceCode: input.ProvinceCode,
	})
	if err != nil {
		return nil, s.mapError(err, "Lỗi khi lấy danh sách quận/huyện")
	}

	districts := make([]*dto.District, len(results))
	for i, result := range results {
		districts[i] = &dto.District{
			Code:         result.Code,
			ProvinceCode: result.ProvinceCode,
			Name:         result.Name,
			NameEn:       result.NameEn,
			FullName:     result.FullName,
			CodeName:     result.CodeName,
		}
	}

	return &dto.GetDistrictsByProvinceCodeResponse{Districts: districts}, nil
}

func (s *service) GetWardsByDistrictCode(ctx context.Context, input *dto.GetWardsByDistrictCodeInput) (*dto.GetWardsByDistrictCodeResponse, error) {
	results, err := s.repository.GetWardsByDistrictCode(ctx, &dto.GetWardsByDistrictCodeParams{
		DistrictCode: input.DistrictCode,
	})
	if err != nil {
		return nil, s.mapError(err, "Lỗi khi lấy danh sách phường/xã")
	}

	wards := make([]*dto.Ward, len(results))
	for i, result := range results {
		wards[i] = &dto.Ward{
			Code:         result.Code,
			DistrictCode: result.DistrictCode,
			Name:         result.Name,
			NameEn:       result.NameEn,
			FullName:     result.FullName,
			CodeName:     result.CodeName,
		}
	}

	return &dto.GetWardsByDistrictCodeResponse{Wards: wards}, nil
}

func (s *service) GetProviderLocationCode(ctx context.Context, input *dto.GetProviderLocationCodeInput) (*dto.GetProviderLocationCodeResponse, error) {
	providerLocationCode, err := s.repository.GetProviderLocationCode(ctx, &dto.GetProviderLocationCodeParams{
		ShippingProviderCode: input.ShippingProviderCode,
		Level:                input.Level,
		InternalCode:         input.InternalCode,
	})
	if err != nil {
		return nil, s.mapError(err, "Lỗi khi lấy mã địa điểm của nhà vận chuyển")
	}

	return &dto.GetProviderLocationCodeResponse{ProviderLocationCode: providerLocationCode}, nil
}

func (s *service) GetAddresses(ctx context.Context, md metadata.RequestMetadata) (*dto.GetAddressesResponse, error) {
	if err := s.requireUser(md); err != nil {
		return nil, s.mapError(err, "Thiếu thông tin người dùng")
	}

	results, err := s.repository.ListAddressesByUserId(ctx, &dto.ListAddressesByUserIdParams{
		UserId: md.UserId,
	})
	if err != nil {
		return nil, s.mapError(err, "Lỗi khi lấy danh sách địa chỉ")
	}

	addresses := make([]*dto.Address, len(results))
	for i, result := range results {
		addresses[i] = toAddress((*dto.GetAddressResult)(result))
	}

	return &dto.GetAddressesResponse{Addresses: addresses}, nil
}

func (s *service) GetAddressById(ctx context.Context, input *dto.GetAddressByIdInput, md metadata.RequestMetadata) (*dto.GetAddressByIdResponse, error) {
	if err := s.requireUser(md); err != nil {
		return nil, s.mapError(err, "Thiếu thông tin người dùng")
	}

	result, err := s.repository.GetAddressByIdAndUserId(ctx, &dto.GetAddressByIdAndUserIdParams{
		AddressId: input.AddressId,
		UserId:    md.UserId,
	})
	if err != nil {
		return nil, s.mapError(err, "Lỗi khi lấy địa chỉ")
	}

	return &dto.GetAddressByIdResponse{Address: toAddress(result)}, nil
}

func (s *service) CreateAddress(ctx context.Context, input *dto.CreateAddressInput, md metadata.RequestMetadata) (*dto.CreateAddressResponse, error) {
	if err := s.requireUser(md); err != nil {
		return nil, s.mapError(err, "Thiếu thông tin người dùng")
	}

	params := &dto.CreateAddressParams{
		UserId:            md.UserId,
		Label:             input.Label,
		Name:              input.Name,
		Phone:             input.Phone,
		ProvinceCode:      input.ProvinceCode,
		DistrictCode:      input.DistrictCode,
		WardCode:          input.WardCode,
		Detail:            input.Detail,
		IsDefaultShipping: input.IsDefaultShipping,
		IsDefaultBilling:  input.IsDefaultBilling,
	}

	var result *dto.CreateAddressResult
	err := s.tx.ExecTx(ctx, func(q sqlc.Querier) error {
		txRepository := NewRepository(q, s.repositoryMapper)

		if params.IsDefaultShipping {
			if err := txRepository.ClearDefaultShippingAddress(ctx, &dto.ClearDefaultShippingAddressParams{UserId: md.UserId}); err != nil {
				return err
			}
		}
		if params.IsDefaultBilling {
			if err := txRepository.ClearDefaultBillingAddress(ctx, &dto.ClearDefaultBillingAddressParams{UserId: md.UserId}); err != nil {
				return err
			}
		}

		created, err := txRepository.CreateAddress(ctx, params)
		if err != nil {
			return err
		}
		result = created
		return nil
	})
	if err != nil {
		return nil, s.mapError(err, "Lỗi khi tạo địa chỉ")
	}

	return &dto.CreateAddressResponse{Address: toAddress((*dto.GetAddressResult)(result))}, nil
}

func (s *service) UpdateAddress(ctx context.Context, input *dto.UpdateAddressInput, md metadata.RequestMetadata) (*dto.UpdateAddressResponse, error) {
	if err := s.requireUser(md); err != nil {
		return nil, s.mapError(err, "Thiếu thông tin người dùng")
	}
	if !hasUpdateField(input) {
		return nil, s.mapError(ErrNoFieldsToUpdate, "Không có trường cập nhật địa chỉ")
	}

	params := &dto.UpdateAddressParams{
		AddressId:         input.AddressId,
		UserId:            md.UserId,
		Label:             input.Label,
		Name:              input.Name,
		Phone:             input.Phone,
		ProvinceCode:      input.ProvinceCode,
		DistrictCode:      input.DistrictCode,
		WardCode:          input.WardCode,
		Detail:            input.Detail,
		IsDefaultShipping: input.IsDefaultShipping,
		IsDefaultBilling:  input.IsDefaultBilling,
	}

	var result *dto.UpdateAddressResult
	err := s.tx.ExecTx(ctx, func(q sqlc.Querier) error {
		txRepository := NewRepository(q, s.repositoryMapper)

		if input.IsDefaultShipping != nil && *input.IsDefaultShipping {
			if err := txRepository.ClearDefaultShippingAddress(ctx, &dto.ClearDefaultShippingAddressParams{UserId: md.UserId}); err != nil {
				return err
			}
		}
		if input.IsDefaultBilling != nil && *input.IsDefaultBilling {
			if err := txRepository.ClearDefaultBillingAddress(ctx, &dto.ClearDefaultBillingAddressParams{UserId: md.UserId}); err != nil {
				return err
			}
		}

		updated, err := txRepository.UpdateAddress(ctx, params)
		if err != nil {
			return err
		}
		result = updated
		return nil
	})
	if err != nil {
		return nil, s.mapError(err, "Lỗi khi cập nhật địa chỉ")
	}

	return &dto.UpdateAddressResponse{Address: toAddress((*dto.GetAddressResult)(result))}, nil
}

func (s *service) DeleteAddress(ctx context.Context, input *dto.DeleteAddressInput, md metadata.RequestMetadata) error {
	if err := s.requireUser(md); err != nil {
		return s.mapError(err, "Thiếu thông tin người dùng")
	}

	err := s.repository.DeleteAddress(ctx, &dto.DeleteAddressParams{
		AddressId: input.AddressId,
		UserId:    md.UserId,
	})
	if err != nil {
		return s.mapError(err, "Lỗi khi xoá địa chỉ")
	}

	return nil
}

func (s *service) requireUser(md metadata.RequestMetadata) error {
	if md.UserId == uuid.Nil {
		return ErrUnauthenticatedRequestMetadata
	}
	return nil
}

func hasUpdateField(input *dto.UpdateAddressInput) bool {
	return input.Label != nil ||
		input.Name != nil ||
		input.Phone != nil ||
		input.ProvinceCode != nil ||
		input.DistrictCode != nil ||
		input.WardCode != nil ||
		input.Detail != nil ||
		input.IsDefaultShipping != nil ||
		input.IsDefaultBilling != nil
}

func toAddress(result *dto.GetAddressResult) *dto.Address {
	if result == nil {
		return nil
	}

	createdAt := result.CreatedAt
	updatedAt := result.UpdatedAt

	return &dto.Address{
		AddressId:         result.AddressId,
		UserId:            result.UserId,
		Label:             result.Label,
		Name:              result.Name,
		Phone:             result.Phone,
		ProvinceCode:      result.ProvinceCode,
		DistrictCode:      result.DistrictCode,
		WardCode:          result.WardCode,
		Detail:            result.Detail,
		IsDefaultShipping: result.IsDefaultShipping,
		IsDefaultBilling:  result.IsDefaultBilling,
		CreatedAt:         &createdAt,
		UpdatedAt:         &updatedAt,
	}
}

func (s *service) mapError(err error, loggerMessage string) error {
	if errors.Is(err, ErrUnauthenticatedRequestMetadata) {
		return s.grpc.Unauthenticated("Bạn cần đăng nhập để thực hiện thao tác này")
	}
	if errors.Is(err, ErrAddressNotFound) {
		return s.grpc.NotFound("Địa chỉ không tồn tại")
	}
	if errors.Is(err, ErrProviderLocationCodeNotFound) {
		return s.grpc.NotFound("Mã địa điểm của nhà vận chuyển không tồn tại")
	}
	if errors.Is(err, ErrInvalidAddressLocation) {
		return s.grpc.InvalidArgument("Thông tin tỉnh/thành, quận/huyện hoặc phường/xã không hợp lệ")
	}
	if errors.Is(err, ErrDefaultAddressConflict) {
		return s.grpc.FailedPrecondition("Mỗi người dùng chỉ được có một địa chỉ mặc định cho từng loại")
	}
	if errors.Is(err, ErrNoFieldsToUpdate) {
		return s.grpc.InvalidArgument("Cần cung cấp ít nhất một trường để cập nhật địa chỉ")
	}

	return s.grpc.MapDBToGRPC(err, loggerMessage)
}
