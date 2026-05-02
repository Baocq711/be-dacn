package dto

type GetDistrictsByProvinceCodeRequest struct {
	ProvinceCode string `field:"provinceCode" validate:"required,max=32" mod:"trim"`
}

type GetWardsByDistrictCodeRequest struct {
	DistrictCode string `field:"districtCode" validate:"required,max=32" mod:"trim"`
}

type GetProviderLocationCodeRequest struct {
	ShippingProviderCode string `field:"shippingProviderCode" validate:"required,max=50" mod:"trim,upper"`
	Level                string `field:"level" validate:"required,oneof=province district ward" mod:"trim,lower"`
	InternalCode         string `field:"internalCode" validate:"required,max=32" mod:"trim"`
}

type GetAddressByIdRequest struct {
	AddressId string `field:"addressId" validate:"required,uuidv7" mod:"trim"`
}

type CreateAddressRequest struct {
	Label             *string `field:"label" validate:"omitempty,max=50" mod:"trim"`
	Name              string  `field:"name" validate:"required,min=1,max=255" mod:"trim"`
	Phone             string  `field:"phone" validate:"required,min=8,max=20" mod:"trim"`
	ProvinceCode      string  `field:"provinceCode" validate:"required,max=32" mod:"trim"`
	DistrictCode      string  `field:"districtCode" validate:"required,max=32" mod:"trim"`
	WardCode          string  `field:"wardCode" validate:"required,max=32" mod:"trim"`
	Detail            string  `field:"detail" validate:"required,min=1,max=500" mod:"trim"`
	IsDefaultShipping bool    `field:"isDefaultShipping" validate:"omitempty"`
	IsDefaultBilling  bool    `field:"isDefaultBilling" validate:"omitempty"`
}

type UpdateAddressRequest struct {
	AddressId         string  `field:"addressId" validate:"required,uuidv7" mod:"trim"`
	Label             *string `field:"label" validate:"omitempty,max=50" mod:"trim"`
	Name              *string `field:"name" validate:"omitempty,min=1,max=255" mod:"trim"`
	Phone             *string `field:"phone" validate:"omitempty,min=8,max=20" mod:"trim"`
	ProvinceCode      *string `field:"provinceCode" validate:"omitempty,max=32" mod:"trim"`
	DistrictCode      *string `field:"districtCode" validate:"omitempty,max=32" mod:"trim"`
	WardCode          *string `field:"wardCode" validate:"omitempty,max=32" mod:"trim"`
	Detail            *string `field:"detail" validate:"omitempty,min=1,max=500" mod:"trim"`
	IsDefaultShipping *bool   `field:"isDefaultShipping" validate:"omitempty"`
	IsDefaultBilling  *bool   `field:"isDefaultBilling" validate:"omitempty"`
}

type DeleteAddressRequest struct {
	AddressId string `field:"addressId" validate:"required,uuidv7" mod:"trim"`
}

type CalculateShippingFeeRequest struct {
	ProvinceCode string `field:"provinceCode" validate:"omitempty" mod:"trim"`
	DistrictCode string `field:"districtCode" validate:"required" mod:"trim"`
	WardCode     string `field:"wardCode" validate:"required" mod:"trim"`
}
