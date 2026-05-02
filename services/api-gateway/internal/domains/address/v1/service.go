package v1

import "context"

type Service interface {
	GetAllProvinces(context.Context) (*GetAllProvincesResult, error)
	GetDistrictsByProvinceCode(context.Context, *GetDistrictsByProvinceCodeInput) (*GetDistrictsByProvinceCodeResult, error)
	GetWardsByDistrictCode(context.Context, *GetWardsByDistrictCodeInput) (*GetWardsByDistrictCodeResult, error)
	GetProviderLocationCode(context.Context, *GetProviderLocationCodeInput) (*GetProviderLocationCodeResult, error)
	CreateAddress(context.Context, *CreateAddressInput) (*CreateAddressResult, error)
	GetAddresses(context.Context) (*GetAddressesResult, error)
	GetAddressById(context.Context, *GetAddressByIdInput) (*GetAddressByIdResult, error)
	UpdateAddress(context.Context, *UpdateAddressInput) (*UpdateAddressResult, error)
	DeleteAddress(context.Context, *DeleteAddressInput) error
	CalculateShippingFee(context.Context, *CalculateShippingFeeInput) (*CalculateShippingFeeResult, error)
}

type service struct {
	client Client
}

type ServiceDeps struct {
	Client Client
}

func NewService(deps ServiceDeps) Service {
	return &service{client: deps.Client}
}

func (s *service) GetAllProvinces(ctx context.Context) (*GetAllProvincesResult, error) {
	return s.client.GetAllProvinces(ctx)
}

func (s *service) GetDistrictsByProvinceCode(ctx context.Context, input *GetDistrictsByProvinceCodeInput) (*GetDistrictsByProvinceCodeResult, error) {
	return s.client.GetDistrictsByProvinceCode(ctx, input)
}

func (s *service) GetWardsByDistrictCode(ctx context.Context, input *GetWardsByDistrictCodeInput) (*GetWardsByDistrictCodeResult, error) {
	return s.client.GetWardsByDistrictCode(ctx, input)
}

func (s *service) GetProviderLocationCode(ctx context.Context, input *GetProviderLocationCodeInput) (*GetProviderLocationCodeResult, error) {
	return s.client.GetProviderLocationCode(ctx, input)
}

func (s *service) CreateAddress(ctx context.Context, input *CreateAddressInput) (*CreateAddressResult, error) {
	return s.client.CreateAddress(ctx, input)
}

func (s *service) GetAddresses(ctx context.Context) (*GetAddressesResult, error) {
	return s.client.GetAddresses(ctx)
}

func (s *service) GetAddressById(ctx context.Context, input *GetAddressByIdInput) (*GetAddressByIdResult, error) {
	return s.client.GetAddressById(ctx, input)
}

func (s *service) UpdateAddress(ctx context.Context, input *UpdateAddressInput) (*UpdateAddressResult, error) {
	return s.client.UpdateAddress(ctx, input)
}

func (s *service) DeleteAddress(ctx context.Context, input *DeleteAddressInput) error {
	return s.client.DeleteAddress(ctx, input)
}

func (s *service) CalculateShippingFee(ctx context.Context, input *CalculateShippingFeeInput) (*CalculateShippingFeeResult, error) {
	return s.client.CalculateShippingFee(ctx, input)
}
