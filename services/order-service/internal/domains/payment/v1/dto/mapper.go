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
// goverter:extend EnumToProtoPaymentMethod
// goverter:extend ProtoToEnumPaymentMethod
// goverter:extend EnumToProtoPaymentStatus
// goverter:extend ProtoToEnumPaymentStatus
type HandlerMapper interface {
	ToGetPaymentRequest(*orderv1.GetPaymentRequest) *GetPaymentRequest
	ToGetPaymentByOrderIdRequest(*orderv1.GetPaymentByOrderIdRequest) *GetPaymentByOrderIdRequest
	ToListPaymentsRequest(*orderv1.ListPaymentsRequest) *ListPaymentsRequest
	ToUpdatePaymentMethodRequest(*orderv1.UpdatePaymentMethodRequest) *UpdatePaymentMethodRequest
	ToUpdatePaymentStatusRequest(*orderv1.UpdatePaymentStatusRequest) *UpdatePaymentStatusRequest
	ToRetryPaymentRequest(*orderv1.RetryPaymentRequest) *RetryPaymentRequest
	ToSoftDeletePaymentRequest(*orderv1.SoftDeletePaymentRequest) *SoftDeletePaymentRequest
	ToRestorePaymentRequest(*orderv1.RestorePaymentRequest) *RestorePaymentRequest
	ToCreatePaymentURLRequest(*orderv1.CreatePaymentURLRequest) *CreatePaymentURLRequest
	ToVNPayIPNRequest(*orderv1.VNPayIPNRequest) *VNPayIPNRequest
	ToVNPayReturnRequest(*orderv1.VNPayReturnRequest) *VNPayReturnRequest
	ToRefundPaymentRequest(*orderv1.RefundPaymentRequest) *RefundPaymentRequest

	ToGetPaymentInput(*GetPaymentRequest) *GetPaymentInput
	ToGetPaymentByOrderIdInput(*GetPaymentByOrderIdRequest) *GetPaymentByOrderIdInput
	ToListPaymentsInput(*ListPaymentsRequest) *ListPaymentsInput
	ToUpdatePaymentMethodInput(*UpdatePaymentMethodRequest) *UpdatePaymentMethodInput
	ToUpdatePaymentStatusInput(*UpdatePaymentStatusRequest) *UpdatePaymentStatusInput
	ToRetryPaymentInput(*RetryPaymentRequest) *RetryPaymentInput
	ToSoftDeletePaymentInput(*SoftDeletePaymentRequest) *SoftDeletePaymentInput
	ToRestorePaymentInput(*RestorePaymentRequest) *RestorePaymentInput
	ToCreatePaymentURLInput(*CreatePaymentURLRequest) *CreatePaymentURLInput
	ToVNPayIPNInput(*VNPayIPNRequest) *VNPayIPNInput
	ToVNPayReturnInput(*VNPayReturnRequest) *VNPayReturnInput
	ToRefundPaymentInput(*RefundPaymentRequest) *RefundPaymentInput

	ToGetPaymentResponse(*GetPaymentResponse) *orderv1.GetPaymentResponse
	ToGetPaymentByOrderIdResponse(*GetPaymentByOrderIdResponse) *orderv1.GetPaymentByOrderIdResponse
	ToListPaymentsResponse(*ListPaymentsResponse) *orderv1.ListPaymentsResponse
	ToUpdatePaymentMethodResponse(*UpdatePaymentMethodResponse) *orderv1.UpdatePaymentMethodResponse
	ToUpdatePaymentStatusResponse(*UpdatePaymentStatusResponse) *orderv1.UpdatePaymentStatusResponse
	ToRetryPaymentResponse(*RetryPaymentResponse) *orderv1.RetryPaymentResponse
	ToSoftDeletePaymentResponse(*SoftDeletePaymentResponse) *orderv1.SoftDeletePaymentResponse
	ToRestorePaymentResponse(*RestorePaymentResponse) *orderv1.RestorePaymentResponse
	ToCreatePaymentURLResponse(*CreatePaymentURLResponse) *orderv1.CreatePaymentURLResponse
	ToVNPayIPNResponse(*VNPayIPNResponse) *orderv1.VNPayIPNResponse
	ToVNPayReturnResponse(*VNPayReturnResponse) *orderv1.VNPayReturnResponse
	ToRefundPaymentResponse(*RefundPaymentResponse) *orderv1.RefundPaymentResponse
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
// goverter:extend EnumToProtoPaymentMethod
// goverter:extend ProtoToEnumPaymentMethod
// goverter:extend EnumToProtoPaymentStatus
// goverter:extend ProtoToEnumPaymentStatus
type RepositoryMapper interface {
	ToCountPaymentsParams(*CountPaymentsParams) *sqlc.CountPaymentsParams
	ToCreatePaymentParams(*CreatePaymentParams) *sqlc.CreatePaymentParams
	ToGetPaymentByIdParams(*GetPaymentByIdParams) *sqlc.GetPaymentByIdParams
	ToGetPaymentByOrderIdParams(*GetPaymentByOrderIdParams) *sqlc.GetPaymentByOrderIdParams
	ToListPaymentsParams(*ListPaymentsParams) *sqlc.ListPaymentsParams
	ToRestorePaymentByIdParams(*RestorePaymentByIdParams) *sqlc.RestorePaymentByIdParams
	ToSoftDeletePaymentByIdParams(*SoftDeletePaymentByIdParams) *sqlc.SoftDeletePaymentByIdParams
	ToUpdatePaymentMethodByOrderIdParams(*UpdatePaymentMethodByOrderIdParams) *sqlc.UpdatePaymentMethodByOrderIdParams
	ToUpdatePaymentStatusByIdParams(*UpdatePaymentStatusByIdParams) *sqlc.UpdatePaymentStatusByIdParams
	ToUpdatePaymentVNPayFieldsByOrderIdParams(*UpdatePaymentVNPayFieldsByOrderIdParams) *sqlc.UpdatePaymentVNPayFieldsByOrderIdParams

	ToCreatePaymentResult(*sqlc.CreatePaymentRow) *CreatePaymentResult
	ToGetPaymentByIdResult(*sqlc.GetPaymentByIdRow) *GetPaymentByIdResult
	ToGetPaymentByOrderIdResult(*sqlc.GetPaymentByOrderIdRow) *GetPaymentByOrderIdResult
	ToListPaymentsResult(*sqlc.ListPaymentsRow) *ListPaymentsResult
	ToRestorePaymentByIdResult(*sqlc.RestorePaymentByIdRow) *RestorePaymentByIdResult
	ToSoftDeletePaymentByIdResult(*sqlc.SoftDeletePaymentByIdRow) *SoftDeletePaymentByIdResult
	ToUpdatePaymentMethodByOrderIdResult(*sqlc.UpdatePaymentMethodByOrderIdRow) *UpdatePaymentMethodByOrderIdResult
	ToUpdatePaymentStatusByIdResult(*sqlc.UpdatePaymentStatusByIdRow) *UpdatePaymentStatusByIdResult
	ToUpdatePaymentVNPayFieldsByOrderIdResult(*sqlc.UpdatePaymentVNPayFieldsByOrderIdRow) *UpdatePaymentVNPayFieldsByOrderIdResult
}
