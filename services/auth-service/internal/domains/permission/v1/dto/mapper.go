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
	ToListPermissionsRequest(*authv1.ListPermissionsRequest) *ListPermissionsRequest
	ToCreatePermissionRequest(*authv1.CreatePermissionRequest) *CreatePermissionRequest
	ToGetPermissionByIdRequest(*authv1.GetPermissionByIdRequest) *GetPermissionByIdRequest
	ToUpdatePermissionRequest(*authv1.UpdatePermissionRequest) *UpdatePermissionRequest
	ToSoftDeletePermissionRequest(*authv1.SoftDeletePermissionRequest) *SoftDeletePermissionRequest
	ToRestorePermissionRequest(*authv1.RestorePermissionRequest) *RestorePermissionRequest
	ToGetPermissionsByCodesRequest(*authv1.GetPermissionsByCodesRequest) *GetPermissionsByCodesRequest

	ToListPermissionsInput(*ListPermissionsRequest) *ListPermissionsInput
	ToCreatePermissionInput(*CreatePermissionRequest) *CreatePermissionInput
	ToGetPermissionByIdInput(*GetPermissionByIdRequest) *GetPermissionByIdInput
	ToUpdatePermissionInput(*UpdatePermissionRequest) *UpdatePermissionInput
	ToSoftDeletePermissionInput(*SoftDeletePermissionRequest) *SoftDeletePermissionInput
	ToRestorePermissionInput(*RestorePermissionRequest) *RestorePermissionInput
	ToGetPermissionsByCodesInput(*GetPermissionsByCodesRequest) *GetPermissionsByCodesInput

	ToListPermissionsResponse(*ListPermissionsResponse) *authv1.ListPermissionsResponse
	ToCreatePermissionResponse(*CreatePermissionResponse) *authv1.CreatePermissionResponse
	ToGetPermissionByIdResponse(*GetPermissionByIdResponse) *authv1.GetPermissionByIdResponse
	ToUpdatePermissionResponse(*UpdatePermissionResponse) *authv1.UpdatePermissionResponse
	ToRestorePermissionResponse(*RestorePermissionResponse) *authv1.RestorePermissionResponse
	ToGetPermissionsByCodesResponse(*GetPermissionsByCodesResponse) *authv1.GetPermissionsByCodesResponse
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
	ToCountPermissionsParams(*CountPermissionsParams) *sqlc.CountPermissionsParams
	ToCreatePermissionParams(*CreatePermissionParams) *sqlc.CreatePermissionParams
	ToGetPermissionByIdParams(*GetPermissionByIdParams) *sqlc.GetPermissionByIdParams
	ToGetPermissionsByCodesParams(*GetPermissionsByCodesParams) *sqlc.GetPermissionsByCodesParams
	ToListPermissionsParams(*ListPermissionsParams) *sqlc.ListPermissionsParams
	ToRestorePermissionParams(*RestorePermissionParams) *sqlc.RestorePermissionParams
	ToSoftDeletePermissionParams(*SoftDeletePermissionParams) *sqlc.SoftDeletePermissionParams
	ToUpdatePermissionParams(*UpdatePermissionParams) *sqlc.UpdatePermissionParams

	ToCreatePermissionResult(*sqlc.CreatePermissionRow) *CreatePermissionResult
	ToGetPermissionByIdResult(*sqlc.GetPermissionByIdRow) *GetPermissionByIdResult
	ToGetPermissionsByCodesResult([]*sqlc.GetPermissionsByCodesRow) []*GetPermissionsByCodesResult
	ToListPermissionsResult([]*sqlc.ListPermissionsRow) []*ListPermissionsResult
	ToRestorePermissionResult(*sqlc.RestorePermissionRow) *RestorePermissionResult
	ToUpdatePermissionResult(*sqlc.UpdatePermissionRow) *UpdatePermissionResult
}
