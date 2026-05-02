package dto

import (
	"github.com/Baocq711/be-dacn/address-service/generated/sqlc"
	addressv1 "github.com/Baocq711/be-dacn/shared/pb/address/v1"
)

//go:generate go run github.com/jmattheis/goverter/cmd/goverter gen ./

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTimestamp
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimePtrToTimestampPtr
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToUUID
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:UUIDToString
type HandlerMapper interface {
	ToGetDistrictsByProvinceCodeRequest(*addressv1.GetDistrictsByProvinceCodeRequest) *GetDistrictsByProvinceCodeRequest
	ToGetWardsByDistrictCodeRequest(*addressv1.GetWardsByDistrictCodeRequest) *GetWardsByDistrictCodeRequest
	ToGetProviderLocationCodeRequest(*addressv1.GetProviderLocationCodeRequest) *GetProviderLocationCodeRequest
	ToGetAddressByIdRequest(*addressv1.GetAddressByIdRequest) *GetAddressByIdRequest
	ToCreateAddressRequest(*addressv1.CreateAddressRequest) *CreateAddressRequest
	ToUpdateAddressRequest(*addressv1.UpdateAddressRequest) *UpdateAddressRequest
	ToDeleteAddressRequest(*addressv1.DeleteAddressRequest) *DeleteAddressRequest
	ToCalculateShippingFeeRequest(*addressv1.CalculateShippingFeeRequest) *CalculateShippingFeeRequest

	ToGetDistrictsByProvinceCodeInput(*GetDistrictsByProvinceCodeRequest) *GetDistrictsByProvinceCodeInput
	ToGetWardsByDistrictCodeInput(*GetWardsByDistrictCodeRequest) *GetWardsByDistrictCodeInput
	ToGetProviderLocationCodeInput(*GetProviderLocationCodeRequest) *GetProviderLocationCodeInput
	ToGetAddressByIdInput(*GetAddressByIdRequest) *GetAddressByIdInput
	ToCreateAddressInput(*CreateAddressRequest) *CreateAddressInput
	ToUpdateAddressInput(*UpdateAddressRequest) *UpdateAddressInput
	ToDeleteAddressInput(*DeleteAddressRequest) *DeleteAddressInput
	ToCalculateShippingFeeInput(*CalculateShippingFeeRequest) *CalculateShippingFeeInput

	ToGetAllProvincesResponse(*GetAllProvincesResponse) *addressv1.GetAllProvincesResponse
	ToGetDistrictsByProvinceCodeResponse(*GetDistrictsByProvinceCodeResponse) *addressv1.GetDistrictsByProvinceCodeResponse
	ToGetWardsByDistrictCodeResponse(*GetWardsByDistrictCodeResponse) *addressv1.GetWardsByDistrictCodeResponse
	ToGetProviderLocationCodeResponse(*GetProviderLocationCodeResponse) *addressv1.GetProviderLocationCodeResponse
	ToGetAddressesResponse(*GetAddressesResponse) *addressv1.GetAddressesResponse
	ToGetAddressByIdResponse(*GetAddressByIdResponse) *addressv1.GetAddressByIdResponse
	ToCreateAddressResponse(*CreateAddressResponse) *addressv1.CreateAddressResponse
	ToUpdateAddressResponse(*UpdateAddressResponse) *addressv1.UpdateAddressResponse
	ToCalculateShippingFeeResponse(*CalculateShippingFeeResponse) *addressv1.CalculateShippingFeeResponse
}

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTimestamp
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimePtrToTimestampPtr
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToUUID
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:UUIDToString
type RepositoryMapper interface {
	ToGetDistrictsByProvinceCodeParams(*GetDistrictsByProvinceCodeParams) *sqlc.GetDistrictsByProvinceCodeParams
	ToGetWardsByDistrictCodeParams(*GetWardsByDistrictCodeParams) *sqlc.GetWardsByDistrictCodeParams
	ToGetProviderLocationCodeParams(*GetProviderLocationCodeParams) *sqlc.GetProviderLocationCodeParams
	ToListAddressesByUserIdParams(*ListAddressesByUserIdParams) *sqlc.ListAddressesByUserIdParams
	ToGetAddressByIdAndUserIdParams(*GetAddressByIdAndUserIdParams) *sqlc.GetAddressByIdAndUserIdParams
	ToClearDefaultShippingAddressParams(*ClearDefaultShippingAddressParams) *sqlc.ClearDefaultShippingAddressParams
	ToClearDefaultBillingAddressParams(*ClearDefaultBillingAddressParams) *sqlc.ClearDefaultBillingAddressParams
	ToCreateAddressParams(*CreateAddressParams) *sqlc.CreateAddressParams
	ToUpdateAddressParams(*UpdateAddressParams) *sqlc.UpdateAddressParams
	ToDeleteAddressParams(*DeleteAddressParams) *sqlc.DeleteAddressParams

	ToProvinceResults([]*sqlc.GetAllProvincesRow) []*ProvinceResult
	ToDistrictResults([]*sqlc.GetDistrictsByProvinceCodeRow) []*DistrictResult
	ToWardResults([]*sqlc.GetWardsByDistrictCodeRow) []*WardResult
	ToListAddressesByUserIdResults([]*sqlc.ListAddressesByUserIdRow) []*ListAddressesByUserIdResult
	ToGetAddressByIdAndUserIdResult(*sqlc.GetAddressByIdAndUserIdRow) *GetAddressResult
	ToCreateAddressResult(*sqlc.CreateAddressRow) *CreateAddressResult
	ToUpdateAddressResult(*sqlc.UpdateAddressRow) *UpdateAddressResult
}
