package dto

import (
	"github.com/Baocq711/be-dacn/order-service/generated/sqlc"
	orderv1 "github.com/Baocq711/be-dacn/shared/pb/order/v1"
)

//go:generate go run github.com/jmattheis/goverter/cmd/goverter gen ./

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/grpc/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/grpc/dto:ToPaginationResponse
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
// goverter:extend EnumToProtoShipmentStatus
// goverter:extend ProtoToEnumShipmentStatus
type HandlerMapper interface {
	ToGetShipmentRequest(*orderv1.GetShipmentRequest) *GetShipmentRequest
	ToGetShipmentByOrderIdRequest(*orderv1.GetShipmentByOrderIdRequest) *GetShipmentByOrderIdRequest
	ToGetShipmentByTrackingNumberRequest(*orderv1.GetShipmentByTrackingNumberRequest) *GetShipmentByTrackingNumberRequest
	ToUpdateShipmentStatusRequest(*orderv1.UpdateShipmentStatusRequest) *UpdateShipmentStatusRequest
	ToUpdateTrackingInfoRequest(*orderv1.UpdateTrackingInfoRequest) *UpdateTrackingInfoRequest
	ToListShipmentsRequest(*orderv1.ListShipmentsRequest) *ListShipmentsRequest
	ToSoftDeleteShipmentRequest(*orderv1.SoftDeleteShipmentRequest) *SoftDeleteShipmentRequest
	ToRestoreShipmentRequest(*orderv1.RestoreShipmentRequest) *RestoreShipmentRequest

	ToGetShipmentInput(*GetShipmentRequest) *GetShipmentInput
	ToGetShipmentByOrderIdInput(*GetShipmentByOrderIdRequest) *GetShipmentByOrderIdInput
	ToGetShipmentByTrackingNumberInput(*GetShipmentByTrackingNumberRequest) *GetShipmentByTrackingNumberInput
	ToUpdateShipmentStatusInput(*UpdateShipmentStatusRequest) *UpdateShipmentStatusInput
	ToUpdateTrackingInfoInput(*UpdateTrackingInfoRequest) *UpdateTrackingInfoInput
	ToListShipmentsInput(*ListShipmentsRequest) *ListShipmentsInput
	ToSoftDeleteShipmentInput(*SoftDeleteShipmentRequest) *SoftDeleteShipmentInput
	ToRestoreShipmentInput(*RestoreShipmentRequest) *RestoreShipmentInput

	ToGetShipmentResponse(*GetShipmentResponse) *orderv1.GetShipmentResponse
	ToGetShipmentByOrderIdResponse(*GetShipmentByOrderIdResponse) *orderv1.GetShipmentByOrderIdResponse
	ToGetShipmentByTrackingNumberResponse(*GetShipmentByTrackingNumberResponse) *orderv1.GetShipmentByTrackingNumberResponse
	ToUpdateShipmentStatusResponse(*UpdateShipmentStatusResponse) *orderv1.UpdateShipmentStatusResponse
	ToUpdateTrackingInfoResponse(*UpdateTrackingInfoResponse) *orderv1.UpdateTrackingInfoResponse
	ToListShipmentsResponse(*ListShipmentsResponse) *orderv1.ListShipmentsResponse
	ToSoftDeleteShipmentResponse(*SoftDeleteShipmentResponse) *orderv1.SoftDeleteShipmentResponse
	ToRestoreShipmentResponse(*RestoreShipmentResponse) *orderv1.RestoreShipmentResponse
}

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/grpc/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/grpc/dto:ToPaginationResponse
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
type RepositoryMapper interface {
	ToCountShipmentsParams(*CountShipmentsParams) *sqlc.CountShipmentsParams
	ToCreateShipmentParams(*CreateShipmentParams) *sqlc.CreateShipmentParams
	ToGetShipmentByIdParams(*GetShipmentByIdParams) *sqlc.GetShipmentByIdParams
	ToGetShipmentByOrderIdParams(*GetShipmentByOrderIdParams) *sqlc.GetShipmentByOrderIdParams
	ToGetShipmentByTrackingNumberParams(*GetShipmentByTrackingNumberParams) *sqlc.GetShipmentByTrackingNumberParams
	ToListShipmentsParams(*ListShipmentsParams) *sqlc.ListShipmentsParams
	ToRestoreShipmentByIdParams(*RestoreShipmentByIdParams) *sqlc.RestoreShipmentByIdParams
	ToSoftDeleteShipmentByIdParams(*SoftDeleteShipmentByIdParams) *sqlc.SoftDeleteShipmentByIdParams
	ToUpdateShipmentStatusByIdParams(*UpdateShipmentStatusByIdParams) *sqlc.UpdateShipmentStatusByIdParams
	ToUpdateTrackingInfoByIdParams(*UpdateTrackingInfoByIdParams) *sqlc.UpdateTrackingInfoByIdParams

	ToCreateShipmentResult(*sqlc.CreateShipmentRow) *CreateShipmentResult
	ToGetShipmentByIdResult(*sqlc.GetShipmentByIdRow) *GetShipmentByIdResult
	ToGetShipmentByOrderIdResult(*sqlc.GetShipmentByOrderIdRow) *GetShipmentByOrderIdResult
	ToGetShipmentByTrackingNumberResult(*sqlc.GetShipmentByTrackingNumberRow) *GetShipmentByTrackingNumberResult
	ToListShipmentsResult([]*sqlc.ListShipmentsRow) []*ListShipmentsResult
	ToRestoreShipmentByIdResult(*sqlc.RestoreShipmentByIdRow) *RestoreShipmentByIdResult
	ToSoftDeleteShipmentByIdResult(*sqlc.SoftDeleteShipmentByIdRow) *SoftDeleteShipmentByIdResult
	ToUpdateShipmentStatusByIdResult(*sqlc.UpdateShipmentStatusByIdRow) *UpdateShipmentStatusByIdResult
	ToUpdateTrackingInfoByIdResult(*sqlc.UpdateTrackingInfoByIdRow) *UpdateTrackingInfoByIdResult
}
