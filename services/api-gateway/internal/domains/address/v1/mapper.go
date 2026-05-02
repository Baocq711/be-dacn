package v1

import addressv1 "github.com/Baocq711/be-dacn/shared/pb/address/v1"

//go:generate go run github.com/jmattheis/goverter/cmd/goverter gen ./

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationResponse
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTimestamp
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToUUID
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:UUIDToString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:MapStringStringToBytes
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:BytesToMapStringString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringSliceToBytes
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:BytesToStringSlice
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
type HandlerMapper interface {
	// goverter:autoMap Uri
	ToGetDistrictsByProvinceCodeInput(*GetDistrictsByProvinceCodeRequest) *GetDistrictsByProvinceCodeInput
	// goverter:autoMap Uri
	ToGetWardsByDistrictCodeInput(*GetWardsByDistrictCodeRequest) *GetWardsByDistrictCodeInput
	// goverter:autoMap Uri
	ToGetProviderLocationCodeInput(*GetProviderLocationCodeRequest) *GetProviderLocationCodeInput
	// goverter:autoMap Uri
	ToGetAddressByIdInput(*GetAddressByIdRequest) *GetAddressByIdInput
	// goverter:autoMap Body
	ToCreateAddressInput(*CreateAddressRequest) *CreateAddressInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToUpdateAddressInput(*UpdateAddressRequest) *UpdateAddressInput
	// goverter:autoMap Uri
	ToDeleteAddressInput(*DeleteAddressRequest) *DeleteAddressInput
	// goverter:autoMap Body
	ToCalculateShippingFeeInput(*CalculateShippingFeeRequest) *CalculateShippingFeeInput

	ToGetAllProvincesResponse(*GetAllProvincesResult) *GetAllProvincesResponse
	ToGetDistrictsByProvinceCodeResponse(*GetDistrictsByProvinceCodeResult) *GetDistrictsByProvinceCodeResponse
	ToGetWardsByDistrictCodeResponse(*GetWardsByDistrictCodeResult) *GetWardsByDistrictCodeResponse
	ToGetProviderLocationCodeResponse(*GetProviderLocationCodeResult) *GetProviderLocationCodeResponse
	ToGetAddressesResponse(*GetAddressesResult) *GetAddressesResponse
	ToGetAddressByIdResponse(*GetAddressByIdResult) *GetAddressByIdResponse
	ToCreateAddressResponse(*CreateAddressResult) *CreateAddressResponse
	ToUpdateAddressResponse(*UpdateAddressResult) *UpdateAddressResponse
	ToCalculateShippingFeeResponse(*CalculateShippingFeeResult) *CalculateShippingFeeResponse
}

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationResponse
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTimestamp
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToUUID
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:UUIDToString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:MapStringStringToBytes
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:BytesToMapStringString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringSliceToBytes
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:BytesToStringSlice
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
type ClientMapper interface {
	ToGetDistrictsByProvinceCodeRequest(*GetDistrictsByProvinceCodeInput) *addressv1.GetDistrictsByProvinceCodeRequest
	ToGetWardsByDistrictCodeRequest(*GetWardsByDistrictCodeInput) *addressv1.GetWardsByDistrictCodeRequest
	ToGetProviderLocationCodeRequest(*GetProviderLocationCodeInput) *addressv1.GetProviderLocationCodeRequest
	ToGetAddressByIdRequest(*GetAddressByIdInput) *addressv1.GetAddressByIdRequest
	ToCreateAddressRequest(*CreateAddressInput) *addressv1.CreateAddressRequest
	ToUpdateAddressRequest(*UpdateAddressInput) *addressv1.UpdateAddressRequest
	ToDeleteAddressRequest(*DeleteAddressInput) *addressv1.DeleteAddressRequest
	ToCalculateShippingFeeRequest(*CalculateShippingFeeInput) *addressv1.CalculateShippingFeeRequest

	ToGetAllProvincesResult(*addressv1.GetAllProvincesResponse) *GetAllProvincesResult
	ToGetDistrictsByProvinceCodeResult(*addressv1.GetDistrictsByProvinceCodeResponse) *GetDistrictsByProvinceCodeResult
	ToGetWardsByDistrictCodeResult(*addressv1.GetWardsByDistrictCodeResponse) *GetWardsByDistrictCodeResult
	ToGetProviderLocationCodeResult(*addressv1.GetProviderLocationCodeResponse) *GetProviderLocationCodeResult
	ToGetAddressesResult(*addressv1.GetAddressesResponse) *GetAddressesResult
	ToGetAddressByIdResult(*addressv1.GetAddressByIdResponse) *GetAddressByIdResult
	ToCreateAddressResult(*addressv1.CreateAddressResponse) *CreateAddressResult
	ToUpdateAddressResult(*addressv1.UpdateAddressResponse) *UpdateAddressResult
	ToCalculateShippingFeeResult(*addressv1.CalculateShippingFeeResponse) *CalculateShippingFeeResult
}
