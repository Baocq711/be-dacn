package v1

import "time"

type ClientTimeoutConfig struct {
	GetAllProvinces            time.Duration
	GetDistrictsByProvinceCode time.Duration
	GetWardsByDistrictCode     time.Duration
	GetProviderLocationCode    time.Duration
	CreateAddress              time.Duration
	GetAddresses               time.Duration
	GetAddressById             time.Duration
	UpdateAddress              time.Duration
	DeleteAddress              time.Duration
	CalculateShippingFee       time.Duration
}

type ClientTimeWaitConfig struct {
	GetAllProvinces            time.Duration
	GetDistrictsByProvinceCode time.Duration
	GetWardsByDistrictCode     time.Duration
	GetProviderLocationCode    time.Duration
	CreateAddress              time.Duration
	GetAddresses               time.Duration
	GetAddressById             time.Duration
	UpdateAddress              time.Duration
	DeleteAddress              time.Duration
	CalculateShippingFee       time.Duration
}
