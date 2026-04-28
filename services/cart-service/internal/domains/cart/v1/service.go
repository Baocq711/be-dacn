package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/cart-service/internal/domains/cart/v1/dto"
	"github.com/Baocq711/be-dacn/cart-service/internal/domains/cart/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	sharedDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	"github.com/google/uuid"
)

const (
	defaultPage  int64 = 1
	defaultLimit int64 = 10
)

type ServiceDeps struct {
	CartRepository Repository

	Grpc *grpc.Error
}

type Service interface {
	AddToCart(context.Context, *dto.AddToCartInput, metadata.RequestMetadata) (*dto.AddToCartResponse, error)
	GetCart(context.Context, *dto.GetCartInput, metadata.RequestMetadata) (*dto.GetCartResponse, error)
	GetAllCarts(context.Context, *dto.GetAllCartsInput, metadata.RequestMetadata) (*dto.GetAllCartsResponse, error)
	UpdateCartItem(context.Context, *dto.UpdateCartItemInput, metadata.RequestMetadata) (*dto.UpdateCartItemResponse, error)
	RemoveFromCart(context.Context, *dto.RemoveFromCartInput, metadata.RequestMetadata) error
	ClearCart(context.Context, *dto.ClearCartInput, metadata.RequestMetadata) error
	GetCartForCheckout(context.Context, *dto.GetCartForCheckoutInput) (*dto.GetCartForCheckoutResponse, error)
	ClearCartAfterCheckout(context.Context, *dto.ClearCartAfterCheckoutInput) error
}

type service struct {
	cartRepository Repository
	grpc           *grpc.Error
}

func NewService(deps ServiceDeps) Service {
	return &service{
		cartRepository: deps.CartRepository,
		grpc:           deps.Grpc,
	}
}

func (s *service) AddToCart(ctx context.Context, input *dto.AddToCartInput, md metadata.RequestMetadata) (*dto.AddToCartResponse, error) {
	if md.UserId == uuid.Nil {
		return nil, s.grpc.Unauthenticated("Bạn cần đăng nhập để thêm sản phẩm vào giỏ hàng")
	}

	cart, err := s.resolveActiveCart(ctx, input.CartId, md.UserId, true)
	if err != nil {
		return nil, err
	}

	item, err := s.cartRepository.UpsertCartItem(ctx, &dto.UpsertCartItemParams{
		CartId:    cart.CartId,
		VariantId: input.VariantId,
		Quantity:  input.Quantity,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi thêm sản phẩm vào giỏ hàng")
	}

	return &dto.AddToCartResponse{CartItem: mapCartItem(item)}, nil
}

func (s *service) GetCart(ctx context.Context, input *dto.GetCartInput, md metadata.RequestMetadata) (*dto.GetCartResponse, error) {
	if md.UserId == uuid.Nil {
		return nil, s.grpc.Unauthenticated("Bạn cần đăng nhập để xem giỏ hàng")
	}

	cart, err := s.resolveActiveCart(ctx, input.CartId, md.UserId, input.CartId == nil)
	if err != nil {
		return nil, err
	}

	detail, err := s.buildCartDetail(ctx, cart)
	if err != nil {
		return nil, err
	}

	return &dto.GetCartResponse{CartDetail: detail}, nil
}

func (s *service) GetAllCarts(ctx context.Context, input *dto.GetAllCartsInput, md metadata.RequestMetadata) (*dto.GetAllCartsResponse, error) {
	if md.UserId == uuid.Nil {
		return nil, s.grpc.Unauthenticated("Bạn cần đăng nhập để xem danh sách giỏ hàng")
	}

	if input.PaginationRequest == nil {
		input.PaginationRequest = &sharedDto.PaginationRequest{}
	}
	if input.Page == nil {
		input.Page = new(int64)
		*input.Page = defaultPage
	}
	if input.Limit == nil {
		input.Limit = new(int64)
		*input.Limit = defaultLimit
	}

	page := max(defaultPage, *input.Page)
	limit := max(defaultPage, *input.Limit)
	offset := (page - 1) * limit

	var order *string
	if input.Order != nil {
		orderStr := input.Order.String()
		order = &orderStr
	}

	carts, err := s.cartRepository.ListCartsByUserId(ctx, &dto.ListCartsByUserIdParams{
		UserId:  md.UserId,
		OrderBy: input.OrderBy,
		Order:   order,
		Limit:   limit,
		Offset:  offset,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh sách giỏ hàng")
	}

	total, err := s.cartRepository.CountCartsByUserId(ctx, &dto.CountCartsByUserIdParams{
		UserId: md.UserId,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi đếm danh sách giỏ hàng")
	}

	details := make([]*dto.CartDetail, len(carts))
	for i, cart := range carts {
		detail, err := s.buildCartDetail(ctx, cart)
		if err != nil {
			return nil, err
		}
		details[i] = detail
	}

	totalPages := (total + limit - 1) / limit

	return &dto.GetAllCartsResponse{
		Carts: details,
		PaginationResponse: &sharedDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  total,
			TotalPages:  totalPages,
		},
	}, nil
}

func (s *service) UpdateCartItem(ctx context.Context, input *dto.UpdateCartItemInput, md metadata.RequestMetadata) (*dto.UpdateCartItemResponse, error) {
	if md.UserId == uuid.Nil {
		return nil, s.grpc.Unauthenticated("Bạn cần đăng nhập để cập nhật giỏ hàng")
	}

	item, err := s.cartRepository.UpdateCartItemQuantityByIdAndUserId(ctx, &dto.UpdateCartItemQuantityByIdAndUserIdParams{
		CartItemId: input.CartItemId,
		Quantity:   input.Quantity,
		UserId:     md.UserId,
	})
	if err != nil {
		if errors.Is(err, ErrCartItemNotFound) {
			return nil, s.grpc.NotFound("Sản phẩm trong giỏ hàng không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi cập nhật sản phẩm trong giỏ hàng")
	}

	return &dto.UpdateCartItemResponse{CartItem: mapCartItem(item)}, nil
}

func (s *service) RemoveFromCart(ctx context.Context, input *dto.RemoveFromCartInput, md metadata.RequestMetadata) error {
	if md.UserId == uuid.Nil {
		return s.grpc.Unauthenticated("Bạn cần đăng nhập để xoá sản phẩm khỏi giỏ hàng")
	}

	rows, err := s.cartRepository.RemoveCartItemByIdAndUserId(ctx, &dto.RemoveCartItemByIdAndUserIdParams{
		CartItemId: input.CartItemId,
		UserId:     md.UserId,
	})
	if err != nil {
		return s.grpc.MapDBToGRPC(err, "Lỗi khi xoá sản phẩm khỏi giỏ hàng")
	}
	if rows == 0 {
		return s.grpc.NotFound("Sản phẩm trong giỏ hàng không tồn tại")
	}
	return nil
}

func (s *service) ClearCart(ctx context.Context, input *dto.ClearCartInput, md metadata.RequestMetadata) error {
	if md.UserId == uuid.Nil {
		return s.grpc.Unauthenticated("Bạn cần đăng nhập để xoá giỏ hàng")
	}

	cart, err := s.resolveActiveCart(ctx, input.CartId, md.UserId, false)
	if err != nil {
		return err
	}

	_, err = s.cartRepository.ClearCartByIdAndUserId(ctx, &dto.ClearCartByIdAndUserIdParams{
		CartId: cart.CartId,
		UserId: md.UserId,
	})
	if err != nil {
		return s.grpc.MapDBToGRPC(err, "Lỗi khi xoá giỏ hàng")
	}
	return nil
}

func (s *service) GetCartForCheckout(ctx context.Context, input *dto.GetCartForCheckoutInput) (*dto.GetCartForCheckoutResponse, error) {
	cart, err := s.cartRepository.GetCartByIdAndUserId(ctx, &dto.GetCartByIdAndUserIdParams{
		CartId: input.CartId,
		UserId: input.UserId,
	})
	if err != nil {
		if errors.Is(err, ErrCartNotFound) {
			return nil, s.grpc.NotFound("Giỏ hàng không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy giỏ hàng để checkout")
	}
	if cart.Status != enum.CartStatusActive {
		return nil, s.grpc.FailedPrecondition("Giỏ hàng không còn hoạt động")
	}

	detail, err := s.buildCartDetail(ctx, cart)
	if err != nil {
		return nil, err
	}
	if len(detail.CartItems) == 0 {
		return nil, s.grpc.FailedPrecondition("Giỏ hàng đang trống")
	}

	return &dto.GetCartForCheckoutResponse{CartDetail: detail}, nil
}

func (s *service) ClearCartAfterCheckout(ctx context.Context, input *dto.ClearCartAfterCheckoutInput) error {
	_, err := s.cartRepository.ClearCartByIdAndUserId(ctx, &dto.ClearCartByIdAndUserIdParams{
		CartId: input.CartId,
		UserId: input.UserId,
	})
	if err != nil {
		return s.grpc.MapDBToGRPC(err, "Lỗi khi xoá sản phẩm sau checkout")
	}

	rows, err := s.cartRepository.CheckoutCartByIdAndUserId(ctx, &dto.CheckoutCartByIdAndUserIdParams{
		CartId: input.CartId,
		UserId: input.UserId,
	})
	if err != nil {
		return s.grpc.MapDBToGRPC(err, "Lỗi khi cập nhật trạng thái giỏ hàng sau checkout")
	}
	if rows == 0 {
		return s.grpc.NotFound("Giỏ hàng không tồn tại hoặc đã checkout")
	}

	return nil
}

func (s *service) resolveActiveCart(ctx context.Context, cartId *uuid.UUID, userId uuid.UUID, createIfMissing bool) (*dto.CartResult, error) {
	if cartId != nil {
		cart, err := s.cartRepository.GetCartByIdAndUserId(ctx, &dto.GetCartByIdAndUserIdParams{
			CartId: *cartId,
			UserId: userId,
		})
		if err != nil {
			if errors.Is(err, ErrCartNotFound) {
				return nil, s.grpc.NotFound("Giỏ hàng không tồn tại")
			}
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy giỏ hàng")
		}
		if cart.Status != enum.CartStatusActive {
			return nil, s.grpc.FailedPrecondition("Giỏ hàng không còn hoạt động")
		}
		return cart, nil
	}

	cart, err := s.cartRepository.GetActiveCartByUserId(ctx, &dto.GetActiveCartByUserIdParams{
		UserId: userId,
	})
	if err == nil {
		return cart, nil
	}
	if !errors.Is(err, ErrCartNotFound) {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy giỏ hàng đang hoạt động")
	}
	if !createIfMissing {
		return nil, s.grpc.NotFound("Giỏ hàng không tồn tại")
	}

	status := enum.CartStatusActive
	cart, err = s.cartRepository.CreateCart(ctx, &dto.CreateCartParams{
		UserId: userId,
		Status: &status,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi tạo giỏ hàng")
	}

	return cart, nil
}

func (s *service) buildCartDetail(ctx context.Context, cart *dto.CartResult) (*dto.CartDetail, error) {
	items, err := s.cartRepository.GetCartItemsByCartId(ctx, &dto.GetCartItemsByCartIdParams{
		CartId: cart.CartId,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy sản phẩm trong giỏ hàng")
	}

	cartItems := make([]*dto.CartItem, len(items))
	for i, item := range items {
		cartItems[i] = mapCartItem(item)
	}

	return &dto.CartDetail{
		Cart:      mapCart(cart),
		CartItems: cartItems,
	}, nil
}

func mapCart(result *dto.CartResult) *dto.Cart {
	if result == nil {
		return nil
	}
	return &dto.Cart{
		CartId:    result.CartId,
		UserId:    result.UserId,
		Name:      result.Name,
		Status:    result.Status,
		CreatedAt: result.CreatedAt,
		UpdatedAt: result.UpdatedAt,
	}
}

func mapCartItem(result *dto.CartItemResult) *dto.CartItem {
	if result == nil {
		return nil
	}
	return &dto.CartItem{
		CartItemId: result.CartItemId,
		CartId:     result.CartId,
		VariantId:  result.VariantId,
		Quantity:   result.Quantity,
		CreatedAt:  result.CreatedAt,
		UpdatedAt:  result.UpdatedAt,
	}
}
