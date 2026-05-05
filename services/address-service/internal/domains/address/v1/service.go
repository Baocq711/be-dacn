package v1

import (
	"context"
	"errors"
	"strconv"

	"github.com/Baocq711/be-dacn/address-service/generated/sqlc"
	ghnV2 "github.com/Baocq711/be-dacn/address-service/internal/clients/ghn/v2"
	"github.com/Baocq711/be-dacn/address-service/internal/domains/address/v1/dto"
	"github.com/Baocq711/be-dacn/address-service/internal/platform/db"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
)

type ServiceDeps struct {
	Repository       Repository
	RepositoryMapper dto.RepositoryMapper
	Tx               db.TxManager
	Grpc             *grpc.Error
	GhnClient        ghnV2.Client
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
	CalculateShippingFee(context.Context, *dto.CalculateShippingFeeInput) (*dto.CalculateShippingFeeResponse, error)
}

type service struct {
	repository       Repository
	repositoryMapper dto.RepositoryMapper
	tx               db.TxManager
	grpc             *grpc.Error
	ghnClient        ghnV2.Client
}

func NewService(deps ServiceDeps) Service {
	return &service{
		repository:       deps.Repository,
		repositoryMapper: deps.RepositoryMapper,
		tx:               deps.Tx,
		grpc:             deps.Grpc,
		ghnClient:        deps.GhnClient,
	}
}

func (s *service) GetAllProvinces(ctx context.Context) (*dto.GetAllProvincesResponse, error) {
	getAllProvincesResults, err := s.repository.GetAllProvinces(ctx)
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh sách tỉnh/thành")
	}

	provinces := make([]*dto.Province, len(getAllProvincesResults))
	for i, result := range getAllProvincesResults {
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
	getDistrictsByProvinceCodeResults, err := s.repository.GetDistrictsByProvinceCode(ctx, &dto.GetDistrictsByProvinceCodeParams{
		ProvinceCode: input.ProvinceCode,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh sách quận/huyện")
	}

	districts := make([]*dto.District, len(getDistrictsByProvinceCodeResults))
	for i, result := range getDistrictsByProvinceCodeResults {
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
	getWardsByDistrictCodeResults, err := s.repository.GetWardsByDistrictCode(ctx, &dto.GetWardsByDistrictCodeParams{
		DistrictCode: input.DistrictCode,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh sách phường/xã")
	}

	wards := make([]*dto.Ward, len(getWardsByDistrictCodeResults))
	for i, result := range getWardsByDistrictCodeResults {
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
		if errors.Is(err, ErrProviderLocationCodeNotFound) {
			return nil, s.grpc.NotFound("Mã địa điểm của nhà vận chuyển không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy mã địa điểm của nhà vận chuyển")
	}

	return &dto.GetProviderLocationCodeResponse{
		ProviderLocationCode: providerLocationCode,
	}, nil
}

func (s *service) GetAddresses(ctx context.Context, md metadata.RequestMetadata) (*dto.GetAddressesResponse, error) {
	listAddressesByUserIdResults, err := s.repository.ListAddressesByUserId(ctx, &dto.ListAddressesByUserIdParams{
		UserId: md.UserId,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh sách địa chỉ")
	}

	addresses := make([]*dto.Address, len(listAddressesByUserIdResults))
	for i, address := range listAddressesByUserIdResults {
		addresses[i] = &dto.Address{
			AddressId:         address.AddressId,
			UserId:            address.UserId,
			Label:             address.Label,
			Name:              address.Name,
			Phone:             address.Phone,
			ProvinceCode:      address.ProvinceCode,
			DistrictCode:      address.DistrictCode,
			WardCode:          address.WardCode,
			Detail:            address.Detail,
			IsDefaultShipping: address.IsDefaultShipping,
			IsDefaultBilling:  address.IsDefaultBilling,
			CreatedAt:         &address.CreatedAt,
			UpdatedAt:         &address.UpdatedAt,
		}
	}

	return &dto.GetAddressesResponse{Addresses: addresses}, nil
}

func (s *service) GetAddressById(ctx context.Context, input *dto.GetAddressByIdInput, md metadata.RequestMetadata) (*dto.GetAddressByIdResponse, error) {
	address, err := s.repository.GetAddressByIdAndUserId(ctx, &dto.GetAddressByIdAndUserIdParams{
		AddressId: input.AddressId,
		UserId:    md.UserId,
	})
	if err != nil {
		if errors.Is(err, ErrAddressNotFound) {
			return nil, s.grpc.NotFound("Địa chỉ không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy địa chỉ")
	}

	return &dto.GetAddressByIdResponse{
		Address: &dto.Address{
			AddressId:         address.AddressId,
			UserId:            address.UserId,
			Label:             address.Label,
			Name:              address.Name,
			Phone:             address.Phone,
			ProvinceCode:      address.ProvinceCode,
			DistrictCode:      address.DistrictCode,
			WardCode:          address.WardCode,
			Detail:            address.Detail,
			IsDefaultShipping: address.IsDefaultShipping,
			IsDefaultBilling:  address.IsDefaultBilling,
			CreatedAt:         &address.CreatedAt,
			UpdatedAt:         &address.UpdatedAt,
		},
	}, nil
}

func (s *service) CreateAddress(ctx context.Context, input *dto.CreateAddressInput, md metadata.RequestMetadata) (*dto.CreateAddressResponse, error) {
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

	var address *dto.CreateAddressResult
	err := s.tx.ExecTx(ctx, func(q sqlc.Querier) error {
		repository := NewRepository(q, s.repositoryMapper)

		if params.IsDefaultShipping {
			if err := repository.ClearDefaultShippingAddress(ctx, &dto.ClearDefaultShippingAddressParams{UserId: md.UserId}); err != nil {
				return err
			}
		}
		if params.IsDefaultBilling {
			if err := repository.ClearDefaultBillingAddress(ctx, &dto.ClearDefaultBillingAddressParams{UserId: md.UserId}); err != nil {
				return err
			}
		}

		created, err := repository.CreateAddress(ctx, params)
		if err != nil {
			return err
		}

		address = created
		return nil
	})
	if err != nil {
		if errors.Is(err, ErrInvalidAddressLocation) {
			return nil, s.grpc.InvalidArgument("Thông tin tỉnh/thành, quận/huyện hoặc phường/xã không hợp lệ")
		}
		if errors.Is(err, ErrDefaultAddressConflict) {
			return nil, s.grpc.FailedPrecondition("Mỗi người dùng chỉ được có một địa chỉ mặc định cho từng loại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi tạo địa chỉ")
	}

	return &dto.CreateAddressResponse{
		Address: &dto.Address{
			AddressId:         address.AddressId,
			UserId:            address.UserId,
			Label:             address.Label,
			Name:              address.Name,
			Phone:             address.Phone,
			ProvinceCode:      address.ProvinceCode,
			DistrictCode:      address.DistrictCode,
			WardCode:          address.WardCode,
			Detail:            address.Detail,
			IsDefaultShipping: address.IsDefaultShipping,
			IsDefaultBilling:  address.IsDefaultBilling,
			CreatedAt:         &address.CreatedAt,
			UpdatedAt:         &address.UpdatedAt,
		},
	}, nil
}

func (s *service) UpdateAddress(ctx context.Context, input *dto.UpdateAddressInput, md metadata.RequestMetadata) (*dto.UpdateAddressResponse, error) {
	if input.Label == nil &&
		input.Name == nil &&
		input.Phone == nil &&
		input.ProvinceCode == nil &&
		input.DistrictCode == nil &&
		input.WardCode == nil &&
		input.Detail == nil &&
		input.IsDefaultShipping == nil &&
		input.IsDefaultBilling == nil {
		return nil, s.grpc.InvalidArgument("Cần cung cấp ít nhất một trường để cập nhật địa chỉ")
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

	var address *dto.UpdateAddressResult
	err := s.tx.ExecTx(ctx, func(q sqlc.Querier) error {
		repository := NewRepository(q, s.repositoryMapper)

		if input.IsDefaultShipping != nil && *input.IsDefaultShipping {
			if err := repository.ClearDefaultShippingAddress(ctx, &dto.ClearDefaultShippingAddressParams{UserId: md.UserId}); err != nil {
				return err
			}
		}
		if input.IsDefaultBilling != nil && *input.IsDefaultBilling {
			if err := repository.ClearDefaultBillingAddress(ctx, &dto.ClearDefaultBillingAddressParams{UserId: md.UserId}); err != nil {
				return err
			}
		}

		updated, err := repository.UpdateAddress(ctx, params)
		if err != nil {
			return err
		}

		address = updated
		return nil
	})
	if err != nil {
		if errors.Is(err, ErrAddressNotFound) {
			return nil, s.grpc.NotFound("Địa chỉ không tồn tại")
		}
		if errors.Is(err, ErrInvalidAddressLocation) {
			return nil, s.grpc.InvalidArgument("Thông tin tỉnh/thành, quận/huyện hoặc phường/xã không hợp lệ")
		}
		if errors.Is(err, ErrDefaultAddressConflict) {
			return nil, s.grpc.FailedPrecondition("Mỗi người dùng chỉ được có một địa chỉ mặc định cho từng loại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi cập nhật địa chỉ")
	}

	return &dto.UpdateAddressResponse{
		Address: &dto.Address{
			AddressId:         address.AddressId,
			UserId:            address.UserId,
			Label:             address.Label,
			Name:              address.Name,
			Phone:             address.Phone,
			ProvinceCode:      address.ProvinceCode,
			DistrictCode:      address.DistrictCode,
			WardCode:          address.WardCode,
			Detail:            address.Detail,
			IsDefaultShipping: address.IsDefaultShipping,
			IsDefaultBilling:  address.IsDefaultBilling,
			CreatedAt:         &address.CreatedAt,
			UpdatedAt:         &address.UpdatedAt,
		},
	}, nil
}

func (s *service) DeleteAddress(ctx context.Context, input *dto.DeleteAddressInput, md metadata.RequestMetadata) error {
	err := s.repository.DeleteAddress(ctx, &dto.DeleteAddressParams{
		AddressId: input.AddressId,
		UserId:    md.UserId,
	})
	if err != nil {
		if errors.Is(err, ErrAddressNotFound) {
			return s.grpc.NotFound("Địa chỉ không tồn tại")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi khi xoá địa chỉ")
	}

	return nil
}

func (s *service) CalculateShippingFee(ctx context.Context, input *dto.CalculateShippingFeeInput) (*dto.CalculateShippingFeeResponse, error) {
	districtCodeGhn, err := s.repository.GetProviderLocationCode(ctx, &dto.GetProviderLocationCodeParams{
		ShippingProviderCode: "GHN",
		Level:                "district",
		InternalCode:         input.DistrictCode,
	})
	if err != nil {
		if errors.Is(err, ErrProviderLocationCodeNotFound) {
			return nil, s.grpc.NotFound("Mã địa điểm của nhà vận chuyển không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy mã quận/huyện của nhà vận chuyển")
	}

	districtCode, err := strconv.Atoi(districtCodeGhn)
	if err != nil || districtCode <= 0 {
		return nil, s.grpc.InvalidArgument("Mã quận/huyện không hợp lệ")
	}

	wardCodeGhn, err := s.repository.GetProviderLocationCode(ctx, &dto.GetProviderLocationCodeParams{
		ShippingProviderCode: "GHN",
		Level:                "ward",
		InternalCode:         input.WardCode,
	})
	if err != nil {
		if errors.Is(err, ErrProviderLocationCodeNotFound) {
			return nil, s.grpc.NotFound("Mã địa điểm của nhà vận chuyển không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy mã phường/xã của nhà vận chuyển")
	}

	calculateShippingFeeRequest := ghnV2.CalculateShippingFeeRequest{
		DistrictCode: districtCode,
		WardCode:     wardCodeGhn,
	}

	shippingFee, err := s.ghnClient.CalculateShippingFee(ctx, &calculateShippingFeeRequest)
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi tính phí vận chuyển")
	}

	return &dto.CalculateShippingFeeResponse{
		ShippingFee: shippingFee,
	}, nil
}
