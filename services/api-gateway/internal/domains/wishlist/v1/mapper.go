package v1

import authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"

//go:generate go run github.com/jmattheis/goverter/cmd/goverter gen ./

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationResponse
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
type HandlerMapper interface {
	// goverter:autoMap Query
	ToGetWishlistInput(*GetWishlistRequest) *GetWishlistInput
	// goverter:autoMap Body
	ToAddToWishlistInput(*AddToWishlistRequest) *AddToWishlistInput
	// goverter:autoMap Body
	ToRemoveFromWishlistInput(*RemoveFromWishlistRequest) *RemoveFromWishlistInput

	ToGetWishlistResponse(*GetWishlistResult) *GetWishlistResponse

	wishlistItemToResponse(*WishlistItem) *WishlistItemResponse
}

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationResponse
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
type ClientMapper interface {
	ToGetWishlistRequest(*GetWishlistInput) *authv1.GetWishlistRequest
	ToAddToWishlistRequest(*AddToWishlistInput) *authv1.AddToWishlistRequest
	ToRemoveFromWishlistRequest(*RemoveFromWishlistInput) *authv1.RemoveFromWishlistRequest

	ToGetWishlistResult(*authv1.GetWishlistResponse) *GetWishlistResult

	wishlistItemToResult(*authv1.WishlistItem) *WishlistItem
}
