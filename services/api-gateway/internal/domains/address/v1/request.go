package v1

type GetDistrictsByProvinceCodeUri struct {
	ProvinceCode string `uri:"provinceCode" validate:"required,max=32" mod:"trim"`
}

type GetDistrictsByProvinceCodeRequest struct {
	Uri GetDistrictsByProvinceCodeUri
}

type GetWardsByDistrictCodeUri struct {
	DistrictCode string `uri:"districtCode" validate:"required,max=32" mod:"trim"`
}

type GetWardsByDistrictCodeRequest struct {
	Uri GetWardsByDistrictCodeUri
}

type GetProviderLocationCodeUri struct {
	ShippingProviderCode string `uri:"shippingProviderCode" validate:"required,max=50" mod:"trim,ucase"`
	Level                string `uri:"level" validate:"required,oneof=province district ward" mod:"trim,lcase"`
	InternalCode         string `uri:"internalCode" validate:"required,max=32" mod:"trim"`
}

type GetProviderLocationCodeRequest struct {
	Uri GetProviderLocationCodeUri
}

type GetAddressByIdUri struct {
	AddressId string `uri:"addressId" validate:"required,uuidv7" mod:"trim"`
}

type GetAddressByIdRequest struct {
	Uri GetAddressByIdUri
}

type CreateAddressBody struct {
	Label             *string `json:"label,omitempty" validate:"omitempty,max=50" mod:"trim"`
	Name              string  `json:"name" validate:"required,min=1,max=255" mod:"trim"`
	Phone             string  `json:"phone" validate:"required,min=8,max=20" mod:"trim"`
	ProvinceCode      string  `json:"provinceCode" validate:"required,max=32" mod:"trim"`
	DistrictCode      string  `json:"districtCode" validate:"required,max=32" mod:"trim"`
	WardCode          string  `json:"wardCode" validate:"required,max=32" mod:"trim"`
	Detail            string  `json:"detail" validate:"required,min=1,max=500" mod:"trim"`
	IsDefaultShipping bool    `json:"isDefaultShipping"`
	IsDefaultBilling  bool    `json:"isDefaultBilling"`
}

type CreateAddressRequest struct {
	Body CreateAddressBody
}

type UpdateAddressUri struct {
	AddressId string `uri:"addressId" validate:"required,uuidv7" mod:"trim"`
}

type UpdateAddressBody struct {
	Label             *string `json:"label,omitempty" validate:"omitempty,max=50" mod:"trim"`
	Name              *string `json:"name,omitempty" validate:"omitempty,min=1,max=255" mod:"trim"`
	Phone             *string `json:"phone,omitempty" validate:"omitempty,min=8,max=20" mod:"trim"`
	ProvinceCode      *string `json:"provinceCode,omitempty" validate:"omitempty,max=32" mod:"trim"`
	DistrictCode      *string `json:"districtCode,omitempty" validate:"omitempty,max=32" mod:"trim"`
	WardCode          *string `json:"wardCode,omitempty" validate:"omitempty,max=32" mod:"trim"`
	Detail            *string `json:"detail,omitempty" validate:"omitempty,min=1,max=500" mod:"trim"`
	IsDefaultShipping *bool   `json:"isDefaultShipping,omitempty"`
	IsDefaultBilling  *bool   `json:"isDefaultBilling,omitempty"`
}

type UpdateAddressRequest struct {
	Uri  UpdateAddressUri
	Body UpdateAddressBody
}

type DeleteAddressUri struct {
	AddressId string `uri:"addressId" validate:"required,uuidv7" mod:"trim"`
}

type DeleteAddressRequest struct {
	Uri DeleteAddressUri
}

type CalculateShippingFeeBody struct {
	ProvinceCode string `json:"provinceCode" validate:"omitempty" mod:"trim"`
	DistrictCode string `json:"districtCode" validate:"required" mod:"trim"`
	WardCode     string `json:"wardCode" validate:"required" mod:"trim"`
}

type CalculateShippingFeeRequest struct {
	Body CalculateShippingFeeBody
}
