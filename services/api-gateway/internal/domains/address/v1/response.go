package v1

import "time"

type ProvinceResponse struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	NameEn   string `json:"nameEn"`
	FullName string `json:"fullName"`
	CodeName string `json:"codeName"`
}

type DistrictResponse struct {
	Code         string `json:"code"`
	ProvinceCode string `json:"provinceCode"`
	Name         string `json:"name"`
	NameEn       string `json:"nameEn"`
	FullName     string `json:"fullName"`
	CodeName     string `json:"codeName"`
}

type WardResponse struct {
	Code         string `json:"code"`
	DistrictCode string `json:"districtCode"`
	Name         string `json:"name"`
	NameEn       string `json:"nameEn"`
	FullName     string `json:"fullName"`
	CodeName     string `json:"codeName"`
}

type AddressResponse struct {
	AddressId         string     `json:"addressId"`
	UserId            string     `json:"userId"`
	Label             *string    `json:"label,omitempty"`
	Name              string     `json:"name"`
	Phone             string     `json:"phone"`
	ProvinceCode      string     `json:"provinceCode"`
	DistrictCode      string     `json:"districtCode"`
	WardCode          string     `json:"wardCode"`
	Detail            string     `json:"detail"`
	IsDefaultShipping bool       `json:"isDefaultShipping"`
	IsDefaultBilling  bool       `json:"isDefaultBilling"`
	CreatedAt         *time.Time `json:"createdAt,omitempty"`
	UpdatedAt         *time.Time `json:"updatedAt,omitempty"`
}

type GetAllProvincesResponse struct {
	Provinces []*ProvinceResponse `json:"provinces"`
}

type GetDistrictsByProvinceCodeResponse struct {
	Districts []*DistrictResponse `json:"districts"`
}

type GetWardsByDistrictCodeResponse struct {
	Wards []*WardResponse `json:"wards"`
}

type GetProviderLocationCodeResponse struct {
	ProviderLocationCode string `json:"providerLocationCode"`
}

type GetAddressesResponse struct {
	Addresses []*AddressResponse `json:"addresses"`
}

type GetAddressByIdResponse struct {
	Address *AddressResponse `json:"address"`
}

type CreateAddressResponse struct {
	Address *AddressResponse `json:"address"`
}

type UpdateAddressResponse struct {
	Address *AddressResponse `json:"address"`
}

type CalculateShippingFeeResponse struct {
	ShippingFee int64
}
