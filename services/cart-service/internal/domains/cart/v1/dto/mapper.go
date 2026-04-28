package dto

import (
	"github.com/Baocq711/be-dacn/cart-service/generated/sqlc"
	cartv1 "github.com/Baocq711/be-dacn/shared/pb/cart/v1"
)

//go:generate go run github.com/jmattheis/goverter/cmd/goverter gen ./

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/grpc/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/grpc/dto:ToPaginationResponse
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTimestamp
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToUUID
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:UUIDToString
// goverter:extend EnumToProtoCartStatus
// goverter:extend ProtoToEnumCartStatus
type HandlerMapper interface {
	ToGetAllCartsRequest(*cartv1.GetAllCartsRequest) *GetAllCartsRequest
	ToGetCartRequest(*cartv1.GetCartRequest) *GetCartRequest
	ToAddToCartRequest(*cartv1.AddToCartRequest) *AddToCartRequest
	ToUpdateCartItemRequest(*cartv1.UpdateCartItemRequest) *UpdateCartItemRequest
	ToRemoveFromCartRequest(*cartv1.RemoveFromCartRequest) *RemoveFromCartRequest
	ToClearCartRequest(*cartv1.ClearCartRequest) *ClearCartRequest
	ToGetCartForCheckoutRequest(*cartv1.GetCartForCheckoutRequest) *GetCartForCheckoutRequest
	ToClearCartAfterCheckoutRequest(*cartv1.ClearCartAfterCheckoutRequest) *ClearCartAfterCheckoutRequest

	ToGetAllCartsInput(*GetAllCartsRequest) *GetAllCartsInput
	ToGetCartInput(*GetCartRequest) *GetCartInput
	ToAddToCartInput(*AddToCartRequest) *AddToCartInput
	ToUpdateCartItemInput(*UpdateCartItemRequest) *UpdateCartItemInput
	ToRemoveFromCartInput(*RemoveFromCartRequest) *RemoveFromCartInput
	ToClearCartInput(*ClearCartRequest) *ClearCartInput
	ToGetCartForCheckoutInput(*GetCartForCheckoutRequest) *GetCartForCheckoutInput
	ToClearCartAfterCheckoutInput(*ClearCartAfterCheckoutRequest) *ClearCartAfterCheckoutInput

	ToGetAllCartsResponse(*GetAllCartsResponse) *cartv1.GetAllCartsResponse
	ToGetCartResponse(*GetCartResponse) *cartv1.GetCartResponse
	ToAddToCartResponse(*AddToCartResponse) *cartv1.AddToCartResponse
	ToUpdateCartItemResponse(*UpdateCartItemResponse) *cartv1.UpdateCartItemResponse
	ToGetCartForCheckoutResponse(*GetCartForCheckoutResponse) *cartv1.GetCartForCheckoutResponse
}

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
type RepositoryMapper interface {
	ToCreateCartParams(*CreateCartParams) *sqlc.CreateCartParams
	ToGetActiveCartByUserIdParams(*GetActiveCartByUserIdParams) *sqlc.GetActiveCartByUserIdParams
	ToGetCartByIdParams(*GetCartByIdParams) *sqlc.GetCartByIdParams
	ToGetCartByIdAndUserIdParams(*GetCartByIdAndUserIdParams) *sqlc.GetCartByIdAndUserIdParams
	ToCountCartsByUserIdParams(*CountCartsByUserIdParams) *sqlc.CountCartsByUserIdParams
	ToListCartsByUserIdParams(*ListCartsByUserIdParams) *sqlc.ListCartsByUserIdParams
	ToGetCartItemsByCartIdParams(*GetCartItemsByCartIdParams) *sqlc.GetCartItemsByCartIdParams
	ToUpsertCartItemParams(*UpsertCartItemParams) *sqlc.UpsertCartItemParams
	ToGetCartItemByIdAndUserIdParams(*GetCartItemByIdAndUserIdParams) *sqlc.GetCartItemByIdAndUserIdParams
	ToUpdateCartItemQuantityByIdAndUserIdParams(*UpdateCartItemQuantityByIdAndUserIdParams) *sqlc.UpdateCartItemQuantityByIdAndUserIdParams
	ToRemoveCartItemByIdAndUserIdParams(*RemoveCartItemByIdAndUserIdParams) *sqlc.RemoveCartItemByIdAndUserIdParams
	ToClearCartByIdAndUserIdParams(*ClearCartByIdAndUserIdParams) *sqlc.ClearCartByIdAndUserIdParams
	ToCheckoutCartByIdAndUserIdParams(*CheckoutCartByIdAndUserIdParams) *sqlc.CheckoutCartByIdAndUserIdParams

	ToCartResult(*sqlc.CreateCartRow) *CartResult
	ToCartResultFromActive(*sqlc.GetActiveCartByUserIdRow) *CartResult
	ToCartResultFromById(*sqlc.GetCartByIdRow) *CartResult
	ToCartResultFromByIdAndUserId(*sqlc.GetCartByIdAndUserIdRow) *CartResult
	ToCartResults([]*sqlc.ListCartsByUserIdRow) []*CartResult
	ToCartItemResult(*sqlc.UpsertCartItemRow) *CartItemResult
	ToCartItemResultFromGet(*sqlc.GetCartItemByIdAndUserIdRow) *CartItemResult
	ToCartItemResultFromUpdate(*sqlc.UpdateCartItemQuantityByIdAndUserIdRow) *CartItemResult
	ToCartItemResults([]*sqlc.GetCartItemsByCartIdRow) []*CartItemResult
}
