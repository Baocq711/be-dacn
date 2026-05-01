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
	ToListPermissionsInput(*ListPermissionsRequest) *ListPermissionsInput
	// goverter:autoMap Body
	ToCreatePermissionInput(*CreatePermissionRequest) *CreatePermissionInput
	// goverter:autoMap Uri
	ToGetPermissionByIdInput(*GetPermissionByIdRequest) *GetPermissionByIdInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToUpdatePermissionInput(*UpdatePermissionRequest) *UpdatePermissionInput
	// goverter:autoMap Uri
	ToSoftDeletePermissionInput(*SoftDeletePermissionRequest) *SoftDeletePermissionInput
	// goverter:autoMap Uri
	ToRestorePermissionInput(*RestorePermissionRequest) *RestorePermissionInput

	ToListPermissionsResponse(*ListPermissionsResult) *ListPermissionsResponse
	ToCreatePermissionResponse(*CreatePermissionResult) *CreatePermissionResponse
	ToGetPermissionByIdResponse(*GetPermissionByIdResult) *GetPermissionByIdResponse
	ToUpdatePermissionResponse(*UpdatePermissionResult) *UpdatePermissionResponse
	ToRestorePermissionResponse(*RestorePermissionResult) *RestorePermissionResponse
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
	ToListPermissionsRequest(*ListPermissionsInput) *authv1.ListPermissionsRequest
	ToCreatePermissionRequest(*CreatePermissionInput) *authv1.CreatePermissionRequest
	ToGetPermissionByIdRequest(*GetPermissionByIdInput) *authv1.GetPermissionByIdRequest
	ToUpdatePermissionRequest(*UpdatePermissionInput) *authv1.UpdatePermissionRequest
	ToSoftDeletePermissionRequest(*SoftDeletePermissionInput) *authv1.SoftDeletePermissionRequest
	ToRestorePermissionRequest(*RestorePermissionInput) *authv1.RestorePermissionRequest

	ToListPermissionsResult(*authv1.ListPermissionsResponse) *ListPermissionsResult
	ToCreatePermissionResult(*authv1.CreatePermissionResponse) *CreatePermissionResult
	ToGetPermissionByIdResult(*authv1.GetPermissionByIdResponse) *GetPermissionByIdResult
	ToUpdatePermissionResult(*authv1.UpdatePermissionResponse) *UpdatePermissionResult
	ToRestorePermissionResult(*authv1.RestorePermissionResponse) *RestorePermissionResult
}
