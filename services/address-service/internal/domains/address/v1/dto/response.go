package dto

import (
	"time"

	"github.com/google/uuid"
)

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
	AddressId         uuid.UUID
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
	CreatedAt         *time.Time
	UpdatedAt         *time.Time
}

type GetAllProvincesResponse struct {
	Provinces []*Province
}

type GetDistrictsByProvinceCodeResponse struct {
	Districts []*District
}

type GetWardsByDistrictCodeResponse struct {
	Wards []*Ward
}

type GetProviderLocationCodeResponse struct {
	ProviderLocationCode string
}

type GetAddressesResponse struct {
	Addresses []*Address
}

type GetAddressByIdResponse struct {
	Address *Address
}

type CreateAddressResponse struct {
	Address *Address
}

type UpdateAddressResponse struct {
	Address *Address
}

type CalculateShippingFeeResponse struct {
	ShippingFee int64
}
