package dto

import (
	"github.com/Baocq711/be-dacn/auth-service/generated/sqlc"
	authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"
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
// goverter:extend EnumToProtoGender
// goverter:extend ProtoToEnumGender
type HandlerMapper interface {
	ToUpdateMeRequest(*authv1.UpdateMeRequest) *UpdateMeRequest
	ToUploadAvatarRequest(*authv1.UploadAvatarRequest) *UploadAvatarRequest
	ToListUsersRequest(*authv1.ListUsersRequest) *ListUsersRequest
	ToGetUserByIdRequest(*authv1.GetUserByIdRequest) *GetUserByIdRequest
	ToUpdateUserByIdRequest(*authv1.UpdateUserByIdRequest) *UpdateUserByIdRequest
	ToDeleteUserByIdRequest(*authv1.DeleteUserByIdRequest) *DeleteUserByIdRequest
	ToCreateUserByAdminRequest(*authv1.CreateUserByAdminRequest) *CreateUserByAdminRequest

	ToGetMeResponse(*GetMeResponse) *authv1.GetMeResponse
	ToUpdateMeResponse(*UpdateMeResponse) *authv1.UpdateMeResponse
	ToUploadAvatarResponse(*UploadAvatarResponse) *authv1.UploadAvatarResponse
	ToListUsersResponse(*ListUsersResponse) *authv1.ListUsersResponse
	ToGetUserByIdResponse(*AdminGetUserByIdResponse) *authv1.GetUserByIdResponse
	ToUpdateUserByIdResponse(*AdminUpdateUserByIdResponse) *authv1.UpdateUserByIdResponse
	ToCreateUserByAdminResponse(*AdminCreateUserResponse) *authv1.CreateUserByAdminResponse

	ToUpdateMeInput(*UpdateMeRequest) *UpdateMeInput
	ToUploadAvatarInput(*UploadAvatarRequest) *UploadAvatarInput
	ToListUsersInput(*ListUsersRequest) *ListUsersInput
	ToAdminGetUserByIdInput(*GetUserByIdRequest) *AdminGetUserByIdInput
	ToAdminUpdateUserByIdInput(*UpdateUserByIdRequest) *AdminUpdateUserByIdInput
	ToDeleteUserInput(*DeleteUserByIdRequest) *DeleteUserInput
	ToAdminCreateUserInput(*CreateUserByAdminRequest) *AdminCreateUserInput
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
	ToCheckUserExistsByEmailParams(*CheckUserExistsByEmailParams) *sqlc.CheckUserExistsByEmailParams
	ToCreateUserParams(*CreateUserParams) *sqlc.CreateUserParams
	ToGetUserByIdParams(*GetUserByIdParams) *sqlc.GetUserByIdParams
	ToUpdateUserAvatarParams(*UpdateUserAvatarParams) *sqlc.UpdateUserAvatarParams
	ToUpdateUserByIdParams(*UpdateUserByIdParams) *sqlc.UpdateUserByIdParams
	ToListUsersParams(*ListUsersParams) *sqlc.ListUsersParams
	ToCountUsersParams(*CountUsersParams) *sqlc.CountUsersParams
	ToAdminUpdateUserByIdParams(*AdminUpdateUserByIdParams) *sqlc.AdminUpdateUserByIdParams
	ToSoftDeleteUserParams(*SoftDeleteUserParams) *sqlc.SoftDeleteUserParams
	ToAdminCreateUserParams(*AdminCreateUserParams) *sqlc.AdminCreateUserParams
	ToGetRoleNameCodeByIdParams(*GetRoleNameCodeByIdParams) *sqlc.GetRoleNameCodeByIdParams

	ToCreateUserResult(*sqlc.CreateUserRow) *CreateUserResult
	ToGetUserByIdResult(*sqlc.GetUserByIdRow) *GetUserByIdResult
	ToUpdateUserByIdResult(*sqlc.UpdateUserByIdRow) *UpdateUserByIdResult
	ToAdminUpdateUserByIdResult(*sqlc.AdminUpdateUserByIdRow) *AdminUpdateUserByIdResult
	ToAdminUserResult(*sqlc.ListUsersRow) *AdminUserResult
	// goverter:ignore RoleCode RoleName
	ToAdminCreateUserResult(*sqlc.AdminCreateUserRow) *AdminCreateUserResult
}
