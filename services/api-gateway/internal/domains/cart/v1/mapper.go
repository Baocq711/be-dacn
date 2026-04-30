package v1

import cartv1 "github.com/Baocq711/be-dacn/shared/pb/cart/v1"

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
	ToGetAllCartsInput(*GetAllCartsRequest) *GetAllCartsInput
	// goverter:autoMap Uri
	ToGetCartInput(*GetCartRequest) *GetCartInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToAddToCartInput(*AddToCartRequest) *AddToCartInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToUpdateCartItemInput(*UpdateCartItemRequest) *UpdateCartItemInput
	// goverter:autoMap Uri
	ToRemoveFromCartInput(*RemoveFromCartRequest) *RemoveFromCartInput
	// goverter:autoMap Uri
	ToClearCartInput(*ClearCartRequest) *ClearCartInput

	ToGetAllCartsResponse(*GetAllCartsResult) *GetAllCartsResponse
	ToGetCartResponse(*GetCartResult) *GetCartResponse
	ToAddToCartResponse(*AddToCartResult) *AddToCartResponse
	ToUpdateCartItemResponse(*UpdateCartItemResult) *UpdateCartItemResponse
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
// goverter:extend cartStatusProtoToString
// goverter:extend cartStatusStringToProto
type ClientMapper interface {
	ToGetAllCartsRequest(*GetAllCartsInput) *cartv1.GetAllCartsRequest
	ToGetCartRequest(*GetCartInput) *cartv1.GetCartRequest
	ToAddToCartRequest(*AddToCartInput) *cartv1.AddToCartRequest
	ToUpdateCartItemRequest(*UpdateCartItemInput) *cartv1.UpdateCartItemRequest
	ToRemoveFromCartRequest(*RemoveFromCartInput) *cartv1.RemoveFromCartRequest
	ToClearCartRequest(*ClearCartInput) *cartv1.ClearCartRequest

	ToGetAllCartsResult(*cartv1.GetAllCartsResponse) *GetAllCartsResult
	ToGetCartResult(*cartv1.GetCartResponse) *GetCartResult
	ToAddToCartResult(*cartv1.AddToCartResponse) *AddToCartResult
	ToUpdateCartItemResult(*cartv1.UpdateCartItemResponse) *UpdateCartItemResult
}
