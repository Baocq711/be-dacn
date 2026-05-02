package dto

import "github.com/google/uuid"

type GetDistrictsByProvinceCodeInput struct {
	ProvinceCode string
}

type GetWardsByDistrictCodeInput struct {
	DistrictCode string
}

type GetProviderLocationCodeInput struct {
	ShippingProviderCode string
	Level                string
	InternalCode         string
}

type GetAddressByIdInput struct {
	AddressId uuid.UUID
}

type CreateAddressInput struct {
	Label             *string
	Name              string
	Phone             string
	ProvinceCode      string
	DistrictCode      string
	WardCode          string
	Detail            string
	IsDefaultShipping bool
	IsDefaultBilling  bool
}

type UpdateAddressInput struct {
	AddressId         uuid.UUID
	Label             *string
	Name              *string
	Phone             *string
	ProvinceCode      *string
	DistrictCode      *string
	WardCode          *string
	Detail            *string
	IsDefaultShipping *bool
	IsDefaultBilling  *bool
}

type DeleteAddressInput struct {
	AddressId uuid.UUID
}

type CalculateShippingFeeInput struct {
	ProvinceCode string
	DistrictCode string
	WardCode     string
}
