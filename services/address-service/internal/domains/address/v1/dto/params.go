package dto

import "github.com/google/uuid"

type GetDistrictsByProvinceCodeParams struct {
	ProvinceCode string
}

type GetWardsByDistrictCodeParams struct {
	DistrictCode string
}

type GetProviderLocationCodeParams struct {
	ShippingProviderCode string
	Level                string
	InternalCode         string
}

type ListAddressesByUserIdParams struct {
	UserId uuid.UUID
}

type GetAddressByIdAndUserIdParams struct {
	AddressId uuid.UUID
	UserId    uuid.UUID
}

type ClearDefaultShippingAddressParams struct {
	UserId uuid.UUID
}

type ClearDefaultBillingAddressParams struct {
	UserId uuid.UUID
}

type CreateAddressParams struct {
	UserId            uuid.UUID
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

type UpdateAddressParams struct {
	AddressId         uuid.UUID
	UserId            uuid.UUID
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

type DeleteAddressParams struct {
	AddressId uuid.UUID
	UserId    uuid.UUID
}
