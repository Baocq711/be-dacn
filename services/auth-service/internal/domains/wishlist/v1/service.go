package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/auth-service/internal/domains/wishlist/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	sharedDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
)

type ServiceDeps struct {
	WishlistRepository Repository

	Grpc *grpc.Error
}

type Service interface {
	GetWishlist(context.Context, *dto.GetWishlistInput, metadata.RequestMetadata) (*dto.GetWishlistResponse, error)
	AddToWishlist(context.Context, *dto.AddToWishlistInput, metadata.RequestMetadata) error
	RemoveFromWishlist(context.Context, *dto.RemoveFromWishlistInput, metadata.RequestMetadata) error
}

type service struct {
	wishlistRepository Repository
	grpc               *grpc.Error
}

func NewService(deps ServiceDeps) Service {
	return &service{
		wishlistRepository: deps.WishlistRepository,
		grpc:               deps.Grpc,
	}
}

func (s *service) GetWishlist(ctx context.Context, input *dto.GetWishlistInput, md metadata.RequestMetadata) (*dto.GetWishlistResponse, error) {
	if input.PaginationRequest == nil {
		input.PaginationRequest = &sharedDto.PaginationRequest{}
	}
	if input.Page == nil {
		input.Page = new(int64)
		*input.Page = 1
	}
	if input.Limit == nil {
		input.Limit = new(int64)
		*input.Limit = 10
	}

	page := max(1, *input.Page)
	limit := max(1, *input.Limit)

	offset := (page - 1) * limit

	var order *string
	if input.Order != nil {
		orderStr := input.Order.String()
		order = &orderStr
	}

	getWishlistByUserIdParams := dto.GetWishlistByUserIdParams{
		UserId:  md.UserId,
		OrderBy: input.OrderBy,
		Order:   order,
		Limit:   limit,
		Offset:  offset,
	}
	items, err := s.wishlistRepository.GetWishlistByUserId(ctx, &getWishlistByUserIdParams)
	if err != nil {
		return nil, s.grpc.WithLoggerMessage("Lỗi khi lấy danh sách yêu thích").WithErr(err).Internal()
	}

	total, err := s.wishlistRepository.CountWishlistByUserId(ctx, &dto.CountWishlistByUserIdParams{
		UserId: md.UserId,
	})
	if err != nil {
		return nil, s.grpc.WithLoggerMessage("Lỗi khi đếm danh sách yêu thích").WithErr(err).Internal()
	}

	wishlistItems := make([]*dto.WishlistItem, len(items))
	for i, item := range items {
		wishlistItems[i] = &dto.WishlistItem{
			WishlistId: item.WishlistId,
			ProductId:  item.ProductId,
			CreatedAt:  item.CreatedAt,
		}
	}

	totalPages := (total + limit - 1) / limit

	return &dto.GetWishlistResponse{
		Items: wishlistItems,
		PaginationResponse: &sharedDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  total,
			TotalPages:  totalPages,
		},
	}, nil
}

func (s *service) AddToWishlist(ctx context.Context, input *dto.AddToWishlistInput, md metadata.RequestMetadata) error {
	err := s.wishlistRepository.AddToWishlist(ctx, &dto.AddToWishlistParams{
		UserId:     md.UserId,
		ProductIds: input.ProductIds,
	})
	if err != nil {
		return s.grpc.MapDBToGRPC(err, "Lỗi khi thêm vào danh sách yêu thích")
	}
	return nil
}

func (s *service) RemoveFromWishlist(ctx context.Context, input *dto.RemoveFromWishlistInput, md metadata.RequestMetadata) error {
	_, err := s.wishlistRepository.RemoveFromWishlist(ctx, &dto.RemoveFromWishlistParams{
		UserId:     md.UserId,
		ProductIds: input.ProductIds,
	})
	if err != nil {
		return s.grpc.WithLoggerMessage("Lỗi khi xóa khỏi danh sách yêu thích").WithErr(err).Internal()
	}
	return nil
}
