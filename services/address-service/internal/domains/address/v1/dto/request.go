package dto

type GetDistrictsByProvinceCodeRequest struct {
	ProvinceCode string `validate:"required,max=32" mod:"trim"`
}

type GetWardsByDistrictCodeRequest struct {
	DistrictCode string `validate:"required,max=32" mod:"trim"`
}

type GetProviderLocationCodeRequest struct {
	ShippingProviderCode string `validate:"required,max=50" mod:"trim,upper"`
	Level                string `validate:"required,oneof=province district ward" mod:"trim,lower"`
	InternalCode         string `validate:"required,max=32" mod:"trim"`
}

type GetAddressByIdRequest struct {
	AddressId string `validate:"required,uuidv7" mod:"trim"`
}

type CreateAddressRequest struct {
	Label             *string `validate:"omitempty,max=50" mod:"trim"`
	Name              string  `validate:"required,min=1,max=255" mod:"trim"`
	Phone             string  `validate:"required,min=8,max=20" mod:"trim"`
	ProvinceCode      string  `validate:"required,max=32" mod:"trim"`
	DistrictCode      string  `validate:"required,max=32" mod:"trim"`
	WardCode          string  `validate:"required,max=32" mod:"trim"`
	Detail            string  `validate:"required,min=1,max=500" mod:"trim"`
	IsDefaultShipping bool    `validate:"omitempty"`
	IsDefaultBilling  bool    `validate:"omitempty"`
}

type UpdateAddressRequest struct {
	AddressId         string  `validate:"required,uuidv7" mod:"trim"`
	Label             *string `validate:"omitempty,max=50" mod:"trim"`
	Name              *string `validate:"omitempty,min=1,max=255" mod:"trim"`
	Phone             *string `validate:"omitempty,min=8,max=20" mod:"trim"`
	ProvinceCode      *string `validate:"omitempty,max=32" mod:"trim"`
	DistrictCode      *string `validate:"omitempty,max=32" mod:"trim"`
	WardCode          *string `validate:"omitempty,max=32" mod:"trim"`
	Detail            *string `validate:"omitempty,min=1,max=500" mod:"trim"`
	IsDefaultShipping *bool   `validate:"omitempty"`
	IsDefaultBilling  *bool   `validate:"omitempty"`
}

type DeleteAddressRequest struct {
	AddressId string `validate:"required,uuidv7" mod:"trim"`
}
