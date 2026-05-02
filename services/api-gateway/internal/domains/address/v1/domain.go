package v1

import "time"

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
	AddressId string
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
	AddressId         string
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
	AddressId string
}

type CalculateShippingFeeInput struct {
	ProvinceCode string
	DistrictCode string
	WardCode     string
}

type Province struct {
	Code     string
	Name     string
	NameEn   string
	FullName string
	CodeName string
}

type District struct {
	Code         string
	ProvinceCode string
	Name         string
	NameEn       string
	FullName     string
	CodeName     string
}

type Ward struct {
	Code         string
	DistrictCode string
	Name         string
	NameEn       string
	FullName     string
	CodeName     string
}

type Address struct {
	AddressId         string
	UserId            string
	Label             *string
	Name              string
	Phone             string
	ProvinceCode      string
	DistrictCode      string
	WardCode          string
	Detail            string
	IsDefaultShipping bool
	IsDefaultBilling  bool
	CreatedAt         *time.Time
	UpdatedAt         *time.Time
}

type GetAllProvincesResult struct {
	Provinces []*Province
}

type GetDistrictsByProvinceCodeResult struct {
	Districts []*District
}

type GetWardsByDistrictCodeResult struct {
	Wards []*Ward
}

type GetProviderLocationCodeResult struct {
	ProviderLocationCode string
}

type GetAddressesResult struct {
	Addresses []*Address
}

type GetAddressByIdResult struct {
	Address *Address
}

type CreateAddressResult struct {
	Address *Address
}

type UpdateAddressResult struct {
	Address *Address
}

type CalculateShippingFeeResult struct {
	ShippingFee int64
}
