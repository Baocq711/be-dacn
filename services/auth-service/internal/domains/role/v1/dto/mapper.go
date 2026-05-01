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
type HandlerMapper interface {
	ToListRolesRequest(*authv1.ListRolesRequest) *ListRolesRequest
	ToCreateRoleRequest(*authv1.CreateRoleRequest) *CreateRoleRequest
	ToGetRoleByIdRequest(*authv1.GetRoleByIdRequest) *GetRoleByIdRequest
	ToUpdateRoleRequest(*authv1.UpdateRoleRequest) *UpdateRoleRequest
	ToSoftDeleteRoleRequest(*authv1.SoftDeleteRoleRequest) *SoftDeleteRoleRequest
	ToRestoreRoleRequest(*authv1.RestoreRoleRequest) *RestoreRoleRequest
	ToReplaceRolePermissionsRequest(*authv1.ReplaceRolePermissionsRequest) *ReplaceRolePermissionsRequest
	ToListUsersByRoleRequest(*authv1.ListUsersByRoleRequest) *ListUsersByRoleRequest
	ToAssignUserRoleRequest(*authv1.AssignUserRoleRequest) *AssignUserRoleRequest
	ToGetUserRoleRequest(*authv1.GetUserRoleRequest) *GetUserRoleRequest
	ToGetRolePermissionsRequest(*authv1.GetRolePermissionsRequest) *GetRolePermissionsRequest
	ToCheckRolePermissionsRequest(*authv1.CheckRolePermissionsRequest) *CheckRolePermissionsRequest

	ToListRolesInput(*ListRolesRequest) *ListRolesInput
	ToCreateRoleInput(*CreateRoleRequest) *CreateRoleInput
	ToGetRoleByIdInput(*GetRoleByIdRequest) *GetRoleByIdInput
	ToUpdateRoleInput(*UpdateRoleRequest) *UpdateRoleInput
	ToSoftDeleteRoleInput(*SoftDeleteRoleRequest) *SoftDeleteRoleInput
	ToRestoreRoleInput(*RestoreRoleRequest) *RestoreRoleInput
	ToReplaceRolePermissionsInput(*ReplaceRolePermissionsRequest) *ReplaceRolePermissionsInput
	ToListUsersByRoleInput(*ListUsersByRoleRequest) *ListUsersByRoleInput
	ToAssignUserRoleInput(*AssignUserRoleRequest) *AssignUserRoleInput
	ToGetUserRoleInput(*GetUserRoleRequest) *GetUserRoleInput
	ToGetRolePermissionsInput(*GetRolePermissionsRequest) *GetRolePermissionsInput
	ToCheckRolePermissionsInput(*CheckRolePermissionsRequest) *CheckRolePermissionsInput

	ToListRolesResponse(*ListRolesResponse) *authv1.ListRolesResponse
	ToCreateRoleResponse(*CreateRoleResponse) *authv1.CreateRoleResponse
	ToGetRoleByIdResponse(*GetRoleByIdResponse) *authv1.GetRoleByIdResponse
	ToUpdateRoleResponse(*UpdateRoleResponse) *authv1.UpdateRoleResponse
	ToRestoreRoleResponse(*RestoreRoleResponse) *authv1.RestoreRoleResponse
	ToReplaceRolePermissionsResponse(*ReplaceRolePermissionsResponse) *authv1.ReplaceRolePermissionsResponse
	ToListUsersByRoleResponse(*ListUsersByRoleResponse) *authv1.ListUsersByRoleResponse
	ToAssignUserRoleResponse(*AssignUserRoleResponse) *authv1.AssignUserRoleResponse
	ToGetUserRoleResponse(*GetUserRoleResponse) *authv1.GetUserRoleResponse
	ToGetRolePermissionsResponse(*GetRolePermissionsResponse) *authv1.GetRolePermissionsResponse
	ToCheckRolePermissionsResponse(*CheckRolePermissionsResponse) *authv1.CheckRolePermissionsResponse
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
	ToAssignUserRoleParams(*AssignUserRoleParams) *sqlc.AssignUserRoleParams
	ToCountListUsersByRoleParams(*CountListUsersByRoleParams) *sqlc.CountListUsersByRoleParams
	ToCountRolesParams(*CountRolesParams) *sqlc.CountRolesParams
	ToCountUsersByRoleIdParams(*CountUsersByRoleIdParams) *sqlc.CountUsersByRoleIdParams
	ToCreateRoleParams(*CreateRoleParams) *sqlc.CreateRoleParams
	ToGetRoleByCodeParams(*GetRoleByCodeParams) *sqlc.GetRoleByCodeParams
	ToGetRoleByIdParams(*GetRoleByIdParams) *sqlc.GetRoleByIdParams
	ToGetUserRoleParams(*GetUserRoleParams) *sqlc.GetUserRoleParams
	ToListRolesParams(*ListRolesParams) *sqlc.ListRolesParams
	ToListUsersByRoleParams(*ListUsersByRoleParams) *sqlc.ListUsersByRoleParams
	ToRestoreRoleParams(*RestoreRoleParams) *sqlc.RestoreRoleParams
	ToSoftDeleteRoleParams(*SoftDeleteRoleParams) *sqlc.SoftDeleteRoleParams
	ToUpdateRoleParams(*UpdateRoleParams) *sqlc.UpdateRoleParams
	ToAddRolePermissionsParams([]*AddRolePermissionsParams) []*sqlc.AddRolePermissionsParams
	ToCountRolePermissionsByCodesParams(*CountRolePermissionsByCodesParams) *sqlc.CountRolePermissionsByCodesParams
	ToDeleteRolePermissionsByPermissionIdParams(*DeleteRolePermissionsByPermissionIdParams) *sqlc.DeleteRolePermissionsByPermissionIdParams
	ToDeleteRolePermissionsByRoleIdParams(*DeleteRolePermissionsByRoleIdParams) *sqlc.DeleteRolePermissionsByRoleIdParams
	ToListPermissionCodesByRoleIdParams(*ListPermissionCodesByRoleIdParams) *sqlc.ListPermissionCodesByRoleIdParams
	ToListPermissionsByRoleIdParams(*ListPermissionsByRoleIdParams) *sqlc.ListPermissionsByRoleIdParams

	ToAssignUserRoleResult(*sqlc.AssignUserRoleRow) *AssignUserRoleResult
	ToCreateRoleResult(*sqlc.CreateRoleRow) *CreateRoleResult
	ToGetRoleByCodeResult(*sqlc.GetRoleByCodeRow) *GetRoleByCodeResult
	ToGetRoleByIdResult(*sqlc.GetRoleByIdRow) *GetRoleByIdResult
	ToGetUserRoleResult(*sqlc.GetUserRoleRow) *GetUserRoleResult
	ToListRolesResult([]*sqlc.ListRolesRow) []*ListRolesResult
	ToListUsersByRoleResult([]*sqlc.ListUsersByRoleRow) []*ListUsersByRoleResult
	ToRestoreRoleResult(*sqlc.RestoreRoleRow) *RestoreRoleResult
	ToUpdateRoleResult(*sqlc.UpdateRoleRow) *UpdateRoleResult
	ToListPermissionsByRoleIdResult([]*sqlc.ListPermissionsByRoleIdRow) []*ListPermissionsByRoleIdResult
}
