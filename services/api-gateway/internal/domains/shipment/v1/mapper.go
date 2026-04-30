package v1

import orderv1 "github.com/Baocq711/be-dacn/shared/pb/order/v1"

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
// goverter:extend ShipmentStatusStringToProto
// goverter:extend ShipmentStatusProtoToString
// goverter:extend EnumToProtoShipmentStatus
// goverter:extend ProtoToEnumShipmentStatus
type HandlerMapper interface {
	// goverter:autoMap Uri
	// goverter:autoMap Query
	ToGetShipmentInput(*GetShipmentRequest) *GetShipmentInput
	// goverter:autoMap Uri
	// goverter:autoMap Query
	ToGetShipmentByOrderIdInput(*GetShipmentByOrderIdRequest) *GetShipmentByOrderIdInput
	// goverter:autoMap Uri
	// goverter:autoMap Query
	ToGetShipmentByTrackingNumberInput(*GetShipmentByTrackingNumberRequest) *GetShipmentByTrackingNumberInput
	// goverter:autoMap Query
	ToListShipmentsInput(*ListShipmentsRequest) *ListShipmentsInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToUpdateShipmentStatusInput(*UpdateShipmentStatusRequest) *UpdateShipmentStatusInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToUpdateTrackingInfoInput(*UpdateTrackingInfoRequest) *UpdateTrackingInfoInput
	// goverter:autoMap Uri
	ToSoftDeleteShipmentInput(*SoftDeleteShipmentRequest) *SoftDeleteShipmentInput
	// goverter:autoMap Uri
	ToRestoreShipmentInput(*RestoreShipmentRequest) *RestoreShipmentInput

	ToGetShipmentResponse(*GetShipmentResult) *GetShipmentResponse
	ToGetShipmentByOrderIdResponse(*GetShipmentByOrderIdResult) *GetShipmentByOrderIdResponse
	ToGetShipmentByTrackingNumberResponse(*GetShipmentByTrackingNumberResult) *GetShipmentByTrackingNumberResponse
	ToListShipmentsResponse(*ListShipmentsResult) *ListShipmentsResponse
	ToUpdateShipmentStatusResponse(*UpdateShipmentStatusResult) *UpdateShipmentStatusResponse
	ToUpdateTrackingInfoResponse(*UpdateTrackingInfoResult) *UpdateTrackingInfoResponse
	ToSoftDeleteShipmentResponse(*SoftDeleteShipmentResult) *SoftDeleteShipmentResponse
	ToRestoreShipmentResponse(*RestoreShipmentResult) *RestoreShipmentResponse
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
// goverter:extend ShipmentStatusStringToProto
// goverter:extend ShipmentStatusProtoToString
// goverter:extend EnumToProtoShipmentStatus
// goverter:extend ProtoToEnumShipmentStatus
type ClientMapper interface {
	ToGetShipmentRequest(*GetShipmentInput) *orderv1.GetShipmentRequest
	ToGetShipmentByOrderIdRequest(*GetShipmentByOrderIdInput) *orderv1.GetShipmentByOrderIdRequest
	ToGetShipmentByTrackingNumberRequest(*GetShipmentByTrackingNumberInput) *orderv1.GetShipmentByTrackingNumberRequest
	ToListShipmentsRequest(*ListShipmentsInput) *orderv1.ListShipmentsRequest
	ToUpdateShipmentStatusRequest(*UpdateShipmentStatusInput) *orderv1.UpdateShipmentStatusRequest
	ToUpdateTrackingInfoRequest(*UpdateTrackingInfoInput) *orderv1.UpdateTrackingInfoRequest
	ToSoftDeleteShipmentRequest(*SoftDeleteShipmentInput) *orderv1.SoftDeleteShipmentRequest
	ToRestoreShipmentRequest(*RestoreShipmentInput) *orderv1.RestoreShipmentRequest

	ToGetShipmentResult(*orderv1.GetShipmentResponse) *GetShipmentResult
	ToGetShipmentByOrderIdResult(*orderv1.GetShipmentByOrderIdResponse) *GetShipmentByOrderIdResult
	ToGetShipmentByTrackingNumberResult(*orderv1.GetShipmentByTrackingNumberResponse) *GetShipmentByTrackingNumberResult
	ToListShipmentsResult(*orderv1.ListShipmentsResponse) *ListShipmentsResult
	ToUpdateShipmentStatusResult(*orderv1.UpdateShipmentStatusResponse) *UpdateShipmentStatusResult
	ToUpdateTrackingInfoResult(*orderv1.UpdateTrackingInfoResponse) *UpdateTrackingInfoResult
	ToSoftDeleteShipmentResult(*orderv1.SoftDeleteShipmentResponse) *SoftDeleteShipmentResult
	ToRestoreShipmentResult(*orderv1.RestoreShipmentResponse) *RestoreShipmentResult
}
