package v1

import authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"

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
	// goverter:autoMap Query
	ToListUsersInput(*ListUsersRequest) *ListUsersInput
	// goverter:autoMap Uri
	ToAdminGetUserByIdInput(*AdminGetUserByIdRequest) *AdminGetUserByIdInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToAdminUpdateUserByIdInput(*AdminUpdateUserByIdRequest) *AdminUpdateUserByIdInput
	// goverter:autoMap Uri
	ToDeleteUserByIdInput(*DeleteUserByIdRequest) *DeleteUserByIdInput
	// goverter:autoMap Body
	ToAdminCreateUserInput(*AdminCreateUserRequest) *AdminCreateUserInput

	ToGetMeResponse(*GetMeResult) *GetMeResponse
	ToUpdateMeResponse(*UpdateMeResult) *UpdateMeResponse
	ToUploadAvatarResponse(*UploadAvatarResult) *UploadAvatarResponse
	ToListUsersResponse(*ListUsersResult) *ListUsersResponse
	ToAdminGetUserByIdResponse(*AdminGetUserByIdResult) *AdminGetUserByIdResponse
	ToAdminUpdateUserByIdResponse(*AdminUpdateUserByIdResult) *AdminUpdateUserByIdResponse
	ToAdminCreateUserResponse(*AdminCreateUserResult) *AdminCreateUserResponse

	userToResponse(*User) *UserResponse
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
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
// goverter:extend EnumToProtoGender
// goverter:extend ProtoToEnumGender
// goverter:extend GenderStringToEnum
// goverter:extend GenderEnumToString
type ClientMapper interface {
	ToUpdateMeRequest(*UpdateMeInput) *authv1.UpdateMeRequest
	ToUploadAvatarRequest(*UploadAvatarInput) *authv1.UploadAvatarRequest
	// goverter:map PaginationRequest Pagination
	// goverter:map PaginationRequest.Search Search
	ToListUsersRequest(*ListUsersInput) *authv1.ListUsersRequest
	ToGetUserByIdRequest(*AdminGetUserByIdInput) *authv1.GetUserByIdRequest
	ToUpdateUserByIdRequest(*AdminUpdateUserByIdInput) *authv1.UpdateUserByIdRequest
	ToDeleteUserByIdRequest(*DeleteUserByIdInput) *authv1.DeleteUserByIdRequest
	ToCreateUserByAdminRequest(*AdminCreateUserInput) *authv1.CreateUserByAdminRequest

	ToGetMeResult(*authv1.GetMeResponse) *GetMeResult
	ToUpdateMeResult(*authv1.UpdateMeResponse) *UpdateMeResult
	ToUploadAvatarResult(*authv1.UploadAvatarResponse) *UploadAvatarResult
	// goverter:map Pagination PaginationResponse
	ToListUsersResult(*authv1.ListUsersResponse) *ListUsersResult
	ToAdminGetUserByIdResult(*authv1.GetUserByIdResponse) *AdminGetUserByIdResult
	ToAdminUpdateUserByIdResult(*authv1.UpdateUserByIdResponse) *AdminUpdateUserByIdResult
	ToAdminCreateUserResult(*authv1.CreateUserByAdminResponse) *AdminCreateUserResult

	userToResult(*authv1.User) *User
}
