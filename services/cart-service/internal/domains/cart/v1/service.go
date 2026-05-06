package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/cart-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/cart-service/internal/domains/cart/v1/dto"
	"github.com/Baocq711/be-dacn/cart-service/internal/domains/cart/v1/enum"
	"github.com/Baocq711/be-dacn/cart-service/internal/platform/db"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	sharedDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
)

const (
	defaultPage  int64 = 1
	defaultLimit int64 = 10
)

type ServiceDeps struct {
	Repository       Repository
	RepositoryMapper dto.RepositoryMapper
	Tx               db.TxManager
	Grpc             *grpc.Error
}

type Service interface {
	AddToCart(context.Context, *dto.AddToCartInput, metadata.RequestMetadata) (*dto.AddToCartResponse, error)
	GetCart(context.Context, *dto.GetCartInput, metadata.RequestMetadata) (*dto.GetCartResponse, error)
	GetAllCarts(context.Context, *dto.GetAllCartsInput, metadata.RequestMetadata) (*dto.GetAllCartsResponse, error)
	UpdateCartItem(context.Context, *dto.UpdateCartItemInput, metadata.RequestMetadata) (*dto.UpdateCartItemResponse, error)
	RemoveFromCart(context.Context, *dto.RemoveFromCartInput, metadata.RequestMetadata) error
	ClearCart(context.Context, *dto.ClearCartInput, metadata.RequestMetadata) error
	GetCartForCheckout(context.Context, *dto.GetCartForCheckoutInput, metadata.RequestMetadata) (*dto.GetCartForCheckoutResponse, error)
	ClearCartAfterCheckout(context.Context, *dto.ClearCartAfterCheckoutInput, metadata.RequestMetadata) error
}

type service struct {
	repository       Repository
	repositoryMapper dto.RepositoryMapper
	tx               db.TxManager
	grpc             *grpc.Error
}

func NewService(deps ServiceDeps) Service {
	return &service{
		repository:       deps.Repository,
		repositoryMapper: deps.RepositoryMapper,
		tx:               deps.Tx,
		grpc:             deps.Grpc,
	}
}

func (s *service) AddToCart(ctx context.Context, input *dto.AddToCartInput, md metadata.RequestMetadata) (*dto.AddToCartResponse, error) {
	var response *dto.AddToCartResponse

	err := s.tx.ExecTx(ctx, func(querier sqlc.Querier) error {
		repository := NewRepository(querier, s.repositoryMapper)

		var cart *dto.CartResult
		var err error

		if input.CartId != nil {
			cart, err = repository.GetCartByIdAndUserId(ctx, &dto.GetCartByIdAndUserIdParams{
				CartId: *input.CartId,
				UserId: md.UserId,
			})
			if err != nil {
				return err
			}
			if cart.Status != enum.CartStatusActive {
				return ErrCartInactive
			}
		} else {
			cart, err = repository.GetActiveCartByUserId(ctx, &dto.GetActiveCartByUserIdParams{
				UserId: md.UserId,
			})
			if err != nil {
				if !errors.Is(err, ErrCartNotFound) {
					return err
				}

				status := enum.CartStatusActive
				cart, err = repository.CreateCart(ctx, &dto.CreateCartParams{
					UserId: md.UserId,
					Status: &status,
				})
				if err != nil {
					return err
				}
			}
		}

		item, err := repository.UpsertCartItem(ctx, &dto.UpsertCartItemParams{
			CartId:    cart.CartId,
			VariantId: input.VariantId,
			Quantity:  input.Quantity,
		})
		if err != nil {
			return err
		}

		response = &dto.AddToCartResponse{
			CartItem: &dto.CartItem{
				CartItemId: item.CartItemId,
				CartId:     item.CartId,
				VariantId:  item.VariantId,
				Quantity:   item.Quantity,
				CreatedAt:  item.CreatedAt,
				UpdatedAt:  item.UpdatedAt,
			},
		}

		return nil
	})
	if err != nil {
		if errors.Is(err, ErrCartNotFound) {
			return nil, s.grpc.NotFound("Giỏ hàng không tồn tại")
		}
		if errors.Is(err, ErrCartInactive) {
			return nil, s.grpc.FailedPrecondition("Giỏ hàng không còn hoạt động")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi thêm sản phẩm vào giỏ hàng")
	}

	return response, nil
}

func (s *service) GetCart(ctx context.Context, input *dto.GetCartInput, md metadata.RequestMetadata) (*dto.GetCartResponse, error) {
	var response *dto.GetCartResponse

	err := s.tx.ExecTx(ctx, func(querier sqlc.Querier) error {
		repository := NewRepository(querier, s.repositoryMapper)

		var cart *dto.CartResult
		var err error

		if input.CartId != nil {
			cart, err = repository.GetCartByIdAndUserId(ctx, &dto.GetCartByIdAndUserIdParams{
				CartId: *input.CartId,
				UserId: md.UserId,
			})
			if err != nil {
				return err
			}
			if cart.Status != enum.CartStatusActive {
				return ErrCartInactive
			}
		} else {
			cart, err = repository.GetActiveCartByUserId(ctx, &dto.GetActiveCartByUserIdParams{
				UserId: md.UserId,
			})
			if err != nil {
				if !errors.Is(err, ErrCartNotFound) {
					return err
				}

				status := enum.CartStatusActive
				cart, err = repository.CreateCart(ctx, &dto.CreateCartParams{
					UserId: md.UserId,
					Status: &status,
				})
				if err != nil {
					return err
				}
			}
		}

		items, err := repository.GetCartItemsByCartId(ctx, &dto.GetCartItemsByCartIdParams{
			CartId: cart.CartId,
		})
		if err != nil {
			return err
		}

		cartItems := make([]*dto.CartItem, len(items))
		for i, item := range items {
			cartItems[i] = &dto.CartItem{
				CartItemId: item.CartItemId,
				CartId:     item.CartId,
				VariantId:  item.VariantId,
				Quantity:   item.Quantity,
				CreatedAt:  item.CreatedAt,
				UpdatedAt:  item.UpdatedAt,
			}
		}

		response = &dto.GetCartResponse{
			CartDetail: &dto.CartDetail{
				Cart: &dto.Cart{
					CartId:    cart.CartId,
					UserId:    cart.UserId,
					Name:      cart.Name,
					Status:    cart.Status,
					CreatedAt: cart.CreatedAt,
					UpdatedAt: cart.UpdatedAt,
				},
				CartItems: cartItems,
			},
		}

		return nil
	})
	if err != nil {
		if errors.Is(err, ErrCartNotFound) {
			return nil, s.grpc.NotFound("Giỏ hàng không tồn tại")
		}
		if errors.Is(err, ErrCartInactive) {
			return nil, s.grpc.FailedPrecondition("Giỏ hàng không còn hoạt động")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy giỏ hàng")
	}

	return response, nil
}

func (s *service) GetAllCarts(ctx context.Context, input *dto.GetAllCartsInput, md metadata.RequestMetadata) (*dto.GetAllCartsResponse, error) {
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
		orderValue := input.Order.String()
		order = &orderValue
	}

	carts, err := s.repository.ListCartsByUserId(ctx, &dto.ListCartsByUserIdParams{
		UserId:  md.UserId,
		OrderBy: input.OrderBy,
		Order:   order,
		Limit:   limit,
		Offset:  offset,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh sách giỏ hàng")
	}

	total, err := s.repository.CountCartsByUserId(ctx, &dto.CountCartsByUserIdParams{
		UserId: md.UserId,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi đếm danh sách giỏ hàng")
	}

	details := make([]*dto.CartDetail, len(carts))
	for i, cart := range carts {
		items, err := s.repository.GetCartItemsByCartId(ctx, &dto.GetCartItemsByCartIdParams{
			CartId: cart.CartId,
		})
		if err != nil {
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy sản phẩm trong giỏ hàng")
		}

		cartItems := make([]*dto.CartItem, len(items))
		for j, item := range items {
			cartItems[j] = &dto.CartItem{
				CartItemId: item.CartItemId,
				CartId:     item.CartId,
				VariantId:  item.VariantId,
				Quantity:   item.Quantity,
				CreatedAt:  item.CreatedAt,
				UpdatedAt:  item.UpdatedAt,
			}
		}

		details[i] = &dto.CartDetail{
			Cart: &dto.Cart{
				CartId:    cart.CartId,
				UserId:    cart.UserId,
				Name:      cart.Name,
				Status:    cart.Status,
				CreatedAt: cart.CreatedAt,
				UpdatedAt: cart.UpdatedAt,
			},
			CartItems: cartItems,
		}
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
	item, err := s.repository.UpdateCartItemQuantityByIdAndUserId(ctx, &dto.UpdateCartItemQuantityByIdAndUserIdParams{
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

	return &dto.UpdateCartItemResponse{
		CartItem: &dto.CartItem{
			CartItemId: item.CartItemId,
			CartId:     item.CartId,
			VariantId:  item.VariantId,
			Quantity:   item.Quantity,
			CreatedAt:  item.CreatedAt,
			UpdatedAt:  item.UpdatedAt,
		},
	}, nil
}

func (s *service) RemoveFromCart(ctx context.Context, input *dto.RemoveFromCartInput, md metadata.RequestMetadata) error {
	rows, err := s.repository.RemoveCartItemByIdAndUserId(ctx, &dto.RemoveCartItemByIdAndUserIdParams{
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
	err := s.tx.ExecTx(ctx, func(querier sqlc.Querier) error {
		repository := NewRepository(querier, s.repositoryMapper)

		var cart *dto.CartResult
		var err error

		if input.CartId != nil {
			cart, err = repository.GetCartByIdAndUserId(ctx, &dto.GetCartByIdAndUserIdParams{
				CartId: *input.CartId,
				UserId: md.UserId,
			})
			if err != nil {
				return err
			}
			if cart.Status != enum.CartStatusActive {
				return ErrCartInactive
			}
		} else {
			cart, err = repository.GetActiveCartByUserId(ctx, &dto.GetActiveCartByUserIdParams{
				UserId: md.UserId,
			})
			if err != nil {
				return err
			}
		}

		_, err = repository.ClearCartByIdAndUserId(ctx, &dto.ClearCartByIdAndUserIdParams{
			CartId: cart.CartId,
			UserId: md.UserId,
		})
		return err
	})
	if err != nil {
		if errors.Is(err, ErrCartNotFound) {
			return s.grpc.NotFound("Giỏ hàng không tồn tại")
		}
		if errors.Is(err, ErrCartInactive) {
			return s.grpc.FailedPrecondition("Giỏ hàng không còn hoạt động")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi khi xoá giỏ hàng")
	}

	return nil
}

func (s *service) GetCartForCheckout(ctx context.Context, input *dto.GetCartForCheckoutInput, md metadata.RequestMetadata) (*dto.GetCartForCheckoutResponse, error) {
	cart, err := s.repository.GetCartByIdAndUserId(ctx, &dto.GetCartByIdAndUserIdParams{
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

	items, err := s.repository.GetCartItemsByCartId(ctx, &dto.GetCartItemsByCartIdParams{
		CartId: cart.CartId,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy sản phẩm trong giỏ hàng")
	}
	if len(items) == 0 {
		return nil, s.grpc.FailedPrecondition("Giỏ hàng đang trống")
	}

	cartItems := make([]*dto.CartItem, len(items))
	for i, item := range items {
		cartItems[i] = &dto.CartItem{
			CartItemId: item.CartItemId,
			CartId:     item.CartId,
			VariantId:  item.VariantId,
			Quantity:   item.Quantity,
			CreatedAt:  item.CreatedAt,
			UpdatedAt:  item.UpdatedAt,
		}
	}

	return &dto.GetCartForCheckoutResponse{
		CartDetail: &dto.CartDetail{
			Cart: &dto.Cart{
				CartId:    cart.CartId,
				UserId:    cart.UserId,
				Name:      cart.Name,
				Status:    cart.Status,
				CreatedAt: cart.CreatedAt,
				UpdatedAt: cart.UpdatedAt,
			},
			CartItems: cartItems,
		},
	}, nil
}

func (s *service) ClearCartAfterCheckout(ctx context.Context, input *dto.ClearCartAfterCheckoutInput, md metadata.RequestMetadata) error {
	err := s.tx.ExecTx(ctx, func(querier sqlc.Querier) error {
		repository := NewRepository(querier, s.repositoryMapper)

		_, err := repository.ClearCartByIdAndUserId(ctx, &dto.ClearCartByIdAndUserIdParams{
			CartId: input.CartId,
			UserId: input.UserId,
		})
		if err != nil {
			return err
		}

		rows, err := repository.CheckoutCartByIdAndUserId(ctx, &dto.CheckoutCartByIdAndUserIdParams{
			CartId: input.CartId,
			UserId: input.UserId,
		})
		if err != nil {
			return err
		}
		if rows == 0 {
			return ErrCartNotFound
		}

		return nil
	})
	if err != nil {
		if errors.Is(err, ErrCartNotFound) {
			return s.grpc.NotFound("Giỏ hàng không tồn tại hoặc đã checkout")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi khi xoá sản phẩm sau checkout")
	}

	return nil
}
