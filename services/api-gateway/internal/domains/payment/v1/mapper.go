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
// goverter:extend PaymentMethodStringToProto
// goverter:extend PaymentMethodProtoToString
// goverter:extend PaymentStatusStringToProto
// goverter:extend PaymentStatusProtoToString
// goverter:extend EnumToProtoPaymentMethod
// goverter:extend ProtoToEnumPaymentMethod
// goverter:extend EnumToProtoPaymentStatus
// goverter:extend ProtoToEnumPaymentStatus
type HandlerMapper interface {
	// goverter:autoMap Uri
	// goverter:autoMap Query
	ToGetPaymentInput(*GetPaymentRequest) *GetPaymentInput
	// goverter:autoMap Uri
	// goverter:autoMap Query
	ToGetPaymentByOrderIdInput(*GetPaymentByOrderIdRequest) *GetPaymentByOrderIdInput
	// goverter:autoMap Query
	ToListPaymentsInput(*ListPaymentsRequest) *ListPaymentsInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToUpdatePaymentMethodInput(*UpdatePaymentMethodRequest) *UpdatePaymentMethodInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToUpdatePaymentStatusInput(*UpdatePaymentStatusRequest) *UpdatePaymentStatusInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToRetryPaymentInput(*RetryPaymentRequest) *RetryPaymentInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToCreatePaymentUrlInput(*CreatePaymentUrlRequest) *CreatePaymentUrlInput
	// goverter:autoMap Uri
	ToSoftDeletePaymentInput(*SoftDeletePaymentRequest) *SoftDeletePaymentInput
	// goverter:autoMap Uri
	ToRestorePaymentInput(*RestorePaymentRequest) *RestorePaymentInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToRefundPaymentInput(*RefundPaymentRequest) *RefundPaymentInput
	// goverter:autoMap Query
	ToVnpayReturnInput(*VnpayReturnRequest) *VnpayReturnInput
	// goverter:autoMap Query
	ToVnpayIpnInput(*VnpayIpnRequest) *VnpayIpnInput

	ToGetPaymentResponse(*GetPaymentResult) *GetPaymentResponse
	ToGetPaymentByOrderIdResponse(*GetPaymentByOrderIdResult) *GetPaymentByOrderIdResponse
	ToListPaymentsResponse(*ListPaymentsResult) *ListPaymentsResponse
	ToUpdatePaymentMethodResponse(*UpdatePaymentMethodResult) *UpdatePaymentMethodResponse
	ToUpdatePaymentStatusResponse(*UpdatePaymentStatusResult) *UpdatePaymentStatusResponse
	ToRetryPaymentResponse(*RetryPaymentResult) *RetryPaymentResponse
	ToCreatePaymentUrlResponse(*CreatePaymentUrlResult) *CreatePaymentUrlResponse
	ToSoftDeletePaymentResponse(*SoftDeletePaymentResult) *SoftDeletePaymentResponse
	ToRestorePaymentResponse(*RestorePaymentResult) *RestorePaymentResponse
	ToRefundPaymentResponse(*RefundPaymentResult) *RefundPaymentResponse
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
// goverter:extend PaymentMethodStringToProto
// goverter:extend PaymentMethodProtoToString
// goverter:extend PaymentStatusStringToProto
// goverter:extend PaymentStatusProtoToString
// goverter:extend EnumToProtoPaymentMethod
// goverter:extend ProtoToEnumPaymentMethod
// goverter:extend EnumToProtoPaymentStatus
// goverter:extend ProtoToEnumPaymentStatus
type ClientMapper interface {
	ToGetPaymentRequest(*GetPaymentInput) *orderv1.GetPaymentRequest
	ToGetPaymentByOrderIdRequest(*GetPaymentByOrderIdInput) *orderv1.GetPaymentByOrderIdRequest
	ToListPaymentsRequest(*ListPaymentsInput) *orderv1.ListPaymentsRequest
	ToUpdatePaymentMethodRequest(*UpdatePaymentMethodInput) *orderv1.UpdatePaymentMethodRequest
	ToUpdatePaymentStatusRequest(*UpdatePaymentStatusInput) *orderv1.UpdatePaymentStatusRequest
	ToRetryPaymentRequest(*RetryPaymentInput) *orderv1.RetryPaymentRequest
	ToCreatePaymentUrlRequest(*CreatePaymentUrlInput) *orderv1.CreatePaymentUrlRequest
	ToSoftDeletePaymentRequest(*SoftDeletePaymentInput) *orderv1.SoftDeletePaymentRequest
	ToRestorePaymentRequest(*RestorePaymentInput) *orderv1.RestorePaymentRequest
	ToRefundPaymentRequest(*RefundPaymentInput) *orderv1.RefundPaymentRequest
	ToVnpayReturnRequest(*VnpayReturnInput) *orderv1.VnpayReturnRequest
	ToVnpayIpnRequest(*VnpayIpnInput) *orderv1.VnpayIpnRequest

	ToGetPaymentResult(*orderv1.GetPaymentResponse) *GetPaymentResult
	ToGetPaymentByOrderIdResult(*orderv1.GetPaymentByOrderIdResponse) *GetPaymentByOrderIdResult
	ToListPaymentsResult(*orderv1.ListPaymentsResponse) *ListPaymentsResult
	ToUpdatePaymentMethodResult(*orderv1.UpdatePaymentMethodResponse) *UpdatePaymentMethodResult
	ToUpdatePaymentStatusResult(*orderv1.UpdatePaymentStatusResponse) *UpdatePaymentStatusResult
	ToRetryPaymentResult(*orderv1.RetryPaymentResponse) *RetryPaymentResult
	ToCreatePaymentUrlResult(*orderv1.CreatePaymentUrlResponse) *CreatePaymentUrlResult
	ToSoftDeletePaymentResult(*orderv1.SoftDeletePaymentResponse) *SoftDeletePaymentResult
	ToRestorePaymentResult(*orderv1.RestorePaymentResponse) *RestorePaymentResult
	ToRefundPaymentResult(*orderv1.RefundPaymentResponse) *RefundPaymentResult
	ToVnpayIpnResult(*orderv1.VnpayIpnResponse) *VnpayIpnResult
	ToVnpayReturnResult(*orderv1.VnpayReturnResponse) *VnpayReturnResult
}
