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
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToUUID
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:UUIDToString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:MapStringStringToBytes
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:BytesToMapStringString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringSliceToBytes
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:BytesToStringSlice
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
type HandlerMapper interface {
	// goverter:autoMap Query
	ToListRolesInput(*ListRolesRequest) *ListRolesInput
	// goverter:autoMap Body
	ToCreateRoleInput(*CreateRoleRequest) *CreateRoleInput
	// goverter:autoMap Uri
	// goverter:autoMap Query
	ToGetRoleByIdInput(*GetRoleByIdRequest) *GetRoleByIdInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToUpdateRoleInput(*UpdateRoleRequest) *UpdateRoleInput
	// goverter:autoMap Uri
	ToSoftDeleteRoleInput(*SoftDeleteRoleRequest) *SoftDeleteRoleInput
	// goverter:autoMap Uri
	ToRestoreRoleInput(*RestoreRoleRequest) *RestoreRoleInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToReplaceRolePermissionsInput(*ReplaceRolePermissionsRequest) *ReplaceRolePermissionsInput
	// goverter:autoMap Uri
	// goverter:autoMap Query
	ToListUsersByRoleInput(*ListUsersByRoleRequest) *ListUsersByRoleInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToAssignUserRoleInput(*AssignUserRoleRequest) *AssignUserRoleInput

	ToListRolesResponse(*ListRolesResult) *ListRolesResponse
	ToCreateRoleResponse(*CreateRoleResult) *CreateRoleResponse
	ToGetRoleByIdResponse(*GetRoleByIdResult) *GetRoleByIdResponse
	ToUpdateRoleResponse(*UpdateRoleResult) *UpdateRoleResponse
	ToRestoreRoleResponse(*RestoreRoleResult) *RestoreRoleResponse
	ToReplaceRolePermissionsResponse(*ReplaceRolePermissionsResult) *ReplaceRolePermissionsResponse
	ToListUsersByRoleResponse(*ListUsersByRoleResult) *ListUsersByRoleResponse
	ToAssignUserRoleResponse(*AssignUserRoleResult) *AssignUserRoleResponse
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
	ToListRolesRequest(*ListRolesInput) *authv1.ListRolesRequest
	ToCreateRoleRequest(*CreateRoleInput) *authv1.CreateRoleRequest
	ToGetRoleByIdRequest(*GetRoleByIdInput) *authv1.GetRoleByIdRequest
	ToUpdateRoleRequest(*UpdateRoleInput) *authv1.UpdateRoleRequest
	ToSoftDeleteRoleRequest(*SoftDeleteRoleInput) *authv1.SoftDeleteRoleRequest
	ToRestoreRoleRequest(*RestoreRoleInput) *authv1.RestoreRoleRequest
	ToReplaceRolePermissionsRequest(*ReplaceRolePermissionsInput) *authv1.ReplaceRolePermissionsRequest
	ToListUsersByRoleRequest(*ListUsersByRoleInput) *authv1.ListUsersByRoleRequest
	ToAssignUserRoleRequest(*AssignUserRoleInput) *authv1.AssignUserRoleRequest

	ToListRolesResult(*authv1.ListRolesResponse) *ListRolesResult
	ToCreateRoleResult(*authv1.CreateRoleResponse) *CreateRoleResult
	ToGetRoleByIdResult(*authv1.GetRoleByIdResponse) *GetRoleByIdResult
	ToUpdateRoleResult(*authv1.UpdateRoleResponse) *UpdateRoleResult
	ToRestoreRoleResult(*authv1.RestoreRoleResponse) *RestoreRoleResult
	ToReplaceRolePermissionsResult(*authv1.ReplaceRolePermissionsResponse) *ReplaceRolePermissionsResult
	ToListUsersByRoleResult(*authv1.ListUsersByRoleResponse) *ListUsersByRoleResult
	ToAssignUserRoleResult(*authv1.AssignUserRoleResponse) *AssignUserRoleResult
}
