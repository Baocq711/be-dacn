package v1

import authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"

//go:generate go run github.com/jmattheis/goverter/cmd/goverter gen ./

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTimestamp
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
// goverter:extend EnumToProtoGender
// goverter:extend ProtoToEnumGender
// goverter:extend GenderStringToEnum
// goverter:extend GenderEnumToString
type HandlerMapper interface {
	// goverter:autoMap Body
	ToUpdateMeInput(*UpdateMeRequest) *UpdateMeInput
	// goverter:autoMap Form
	ToUploadAvatarInput(*UploadAvatarRequest) *UploadAvatarInput

	ToGetMeResponse(*GetMeResult) *GetMeResponse
	ToUpdateMeResponse(*UpdateMeResult) *UpdateMeResponse
	ToUploadAvatarResponse(*UploadAvatarResult) *UploadAvatarResponse

	userToResponse(*User) *UserResponse
}

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTimestamp
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
// goverter:extend EnumToProtoGender
// goverter:extend ProtoToEnumGender
// goverter:extend GenderStringToEnum
// goverter:extend GenderEnumToString
type ClientMapper interface {
	ToUpdateMeRequest(*UpdateMeInput) *authv1.UpdateMeRequest
	ToUploadAvatarRequest(*UploadAvatarInput) *authv1.UploadAvatarRequest

	ToGetMeResult(*authv1.GetMeResponse) *GetMeResult
	ToUpdateMeResult(*authv1.UpdateMeResponse) *UpdateMeResult
	ToUploadAvatarResult(*authv1.UploadAvatarResponse) *UploadAvatarResult

	userToResult(*authv1.User) *User
}
