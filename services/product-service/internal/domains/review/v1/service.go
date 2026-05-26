package v1

import (
	"context"
	"errors"

	productDtoV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/product/v1/dto"
	"github.com/Baocq711/be-dacn/product-service/internal/domains/review/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	sharedDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
)

const (
	defaultPage  int64 = 1
	defaultLimit int64 = 10
)

type ProductRepository interface {
	CheckProductExists(context.Context, *productDtoV1.CheckProductExistsParams) (bool, error)
}

type ServiceDeps struct {
	Repository        Repository
	ProductRepository ProductRepository
	Grpc              *grpc.Error
}

type Service interface {
	CreateReview(context.Context, *dto.CreateReviewInput, metadata.RequestMetadata) (*dto.CreateReviewResponse, error)
	GetReviewById(context.Context, *dto.GetReviewByIdInput, metadata.RequestMetadata) (*dto.GetReviewResponse, error)
	ListReviewsByProductId(context.Context, *dto.ListReviewsByProductIdInput, metadata.RequestMetadata) (*dto.ListReviewsResponse, error)
	ListReviews(context.Context, *dto.ListReviewsInput, metadata.RequestMetadata) (*dto.ListReviewsResponse, error)
	GetProductRatingStats(context.Context, *dto.GetProductRatingStatsInput, metadata.RequestMetadata) (*dto.GetProductRatingStatsResponse, error)
	ApproveReview(context.Context, *dto.ApproveReviewInput, metadata.RequestMetadata) (*dto.ApproveReviewResponse, error)
	ModerateReview(context.Context, *dto.ModerateReviewInput, metadata.RequestMetadata) (*dto.ModerateReviewResponse, error)
	DeleteReview(context.Context, *dto.DeleteReviewInput, metadata.RequestMetadata) error
}

type service struct {
	repository        Repository
	productRepository ProductRepository
	grpc              *grpc.Error
}

func NewService(deps ServiceDeps) Service {
	return &service{
		repository:        deps.Repository,
		productRepository: deps.ProductRepository,
		grpc:              deps.Grpc,
	}
}

func (s *service) CreateReview(ctx context.Context, input *dto.CreateReviewInput, md metadata.RequestMetadata) (*dto.CreateReviewResponse, error) {
	exists, err := s.productRepository.CheckProductExists(ctx, &productDtoV1.CheckProductExistsParams{
		ProductId: input.ProductId,
	})
	if err != nil {
		if errors.Is(err, ErrReviewNotFound) {
			return nil, s.grpc.NotFound("Đánh giá không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra sản phẩm tồn tại")
	}
	if !exists {
		return nil, s.grpc.NotFound("Sản phẩm không tồn tại")
	}

	alreadyReviewed, err := s.repository.CheckUserReviewedOrder(ctx, &dto.CheckUserReviewedOrderParams{
		UserId:    md.UserId,
		OrderId:   input.OrderId,
		ProductId: input.ProductId,
	})
	if err != nil {
		if errors.Is(err, ErrReviewNotFound) {
			return nil, s.grpc.NotFound("Đánh giá không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra đã đánh giá")
	}
	if alreadyReviewed {
		return nil, s.grpc.AlreadyExists("Bạn đã đánh giá sản phẩm này trong đơn hàng rồi")
	}

	result, err := s.repository.CreateReview(ctx, &dto.CreateReviewParams{
		ProductId: input.ProductId,
		UserId:    md.UserId,
		OrderId:   input.OrderId,
		Rating:    input.Rating,
		Comment:   input.Comment,
		Images:    input.Images,
	})
	if err != nil {
		if errors.Is(err, ErrReviewNotFound) {
			return nil, s.grpc.NotFound("Đánh giá không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi tạo đánh giá")
	}

	return &dto.CreateReviewResponse{
		Review: &dto.Review{
			ReviewId:   result.ReviewId,
			ProductId:  result.ProductId,
			UserId:     result.UserId,
			OrderId:    result.OrderId,
			Rating:     result.Rating,
			Comment:    result.Comment,
			Images:     result.Images,
			IsApproved: result.IsApproved,
			CreatedAt:  result.CreatedAt,
			UpdatedAt:  result.UpdatedAt,
		},
	}, nil
}

func (s *service) GetReviewById(ctx context.Context, input *dto.GetReviewByIdInput, md metadata.RequestMetadata) (*dto.GetReviewResponse, error) {
	result, err := s.repository.GetReviewById(ctx, &dto.GetReviewByIdParams{
		ReviewId: input.ReviewId,
	})
	if err != nil {
		if errors.Is(err, ErrReviewNotFound) {
			return nil, s.grpc.NotFound("Đánh giá không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy đánh giá theo Id")
	}

	return &dto.GetReviewResponse{
		Review: &dto.Review{
			ReviewId:   result.ReviewId,
			ProductId:  result.ProductId,
			UserId:     result.UserId,
			OrderId:    result.OrderId,
			Rating:     result.Rating,
			Comment:    result.Comment,
			Images:     result.Images,
			IsApproved: result.IsApproved,
			CreatedAt:  result.CreatedAt,
			UpdatedAt:  result.UpdatedAt,
		},
	}, nil
}

func (s *service) ListReviewsByProductId(ctx context.Context, input *dto.ListReviewsByProductIdInput, md metadata.RequestMetadata) (*dto.ListReviewsResponse, error) {
	page := defaultPage
	limit := defaultLimit
	var order *string

	if input.PaginationRequest != nil {
		if input.Page != nil && *input.Page > 0 {
			page = *input.Page
		}
		if input.Limit != nil && *input.Limit > 0 {
			limit = *input.Limit
		}
		if input.Order != nil {
			value := input.Order.String()
			order = &value
		}
	}

	if limit == 0 {
		limit = defaultLimit
	}

	offset := (page - 1) * limit

	results, err := s.repository.ListApprovedReviewsByProductId(ctx, &dto.ListApprovedReviewsByProductIdParams{
		ProductId: input.ProductId,
		OrderBy:   input.OrderBy,
		Order:     order,
		Offset:    offset,
		Limit:     limit,
	})
	if err != nil {
		if errors.Is(err, ErrReviewNotFound) {
			return nil, s.grpc.NotFound("Đánh giá không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh sách đánh giá")
	}

	totalItems, err := s.repository.CountApprovedReviewsByProductId(ctx, &dto.CountApprovedReviewsByProductIdParams{
		ProductId: input.ProductId,
	})
	if err != nil {
		if errors.Is(err, ErrReviewNotFound) {
			return nil, s.grpc.NotFound("Đánh giá không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi đếm đánh giá")
	}

	reviews := make([]*dto.Review, len(results))
	for i, result := range results {
		reviews[i] = &dto.Review{
			ReviewId:   result.ReviewId,
			ProductId:  result.ProductId,
			UserId:     result.UserId,
			OrderId:    result.OrderId,
			Rating:     result.Rating,
			Comment:    result.Comment,
			Images:     result.Images,
			IsApproved: result.IsApproved,
			CreatedAt:  result.CreatedAt,
			UpdatedAt:  result.UpdatedAt,
		}
	}

	return &dto.ListReviewsResponse{
		Reviews: reviews,
		PaginationResponse: &sharedDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  totalItems,
			TotalPages:  (totalItems + limit - 1) / limit,
		},
	}, nil
}

func (s *service) ListReviews(ctx context.Context, input *dto.ListReviewsInput, md metadata.RequestMetadata) (*dto.ListReviewsResponse, error) {
	page := defaultPage
	limit := defaultLimit
	var order *string

	if input.PaginationRequest != nil {
		if input.Page != nil && *input.Page > 0 {
			page = *input.Page
		}
		if input.Limit != nil && *input.Limit > 0 {
			limit = *input.Limit
		}
		if input.Order != nil {
			value := input.Order.String()
			order = &value
		}
	}

	if limit == 0 {
		limit = defaultLimit
	}

	offset := (page - 1) * limit

	results, err := s.repository.ListReviews(ctx, &dto.ListReviewsParams{
		ProductId:  input.ProductId,
		UserId:     input.UserId,
		IsApproved: input.IsApproved,
		Rating:     input.Rating,
		OrderBy:    input.OrderBy,
		Order:      order,
		Offset:     offset,
		Limit:      limit,
	})
	if err != nil {
		if errors.Is(err, ErrReviewNotFound) {
			return nil, s.grpc.NotFound("Đánh giá không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh sách đánh giá")
	}

	totalItems, err := s.repository.CountReviews(ctx, &dto.CountReviewsParams{
		ProductId:  input.ProductId,
		UserId:     input.UserId,
		IsApproved: input.IsApproved,
		Rating:     input.Rating,
	})
	if err != nil {
		if errors.Is(err, ErrReviewNotFound) {
			return nil, s.grpc.NotFound("Đánh giá không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi đếm đánh giá")
	}

	reviews := make([]*dto.Review, len(results))
	for i, result := range results {
		reviews[i] = &dto.Review{
			ReviewId:   result.ReviewId,
			ProductId:  result.ProductId,
			UserId:     result.UserId,
			OrderId:    result.OrderId,
			Rating:     result.Rating,
			Comment:    result.Comment,
			Images:     result.Images,
			IsApproved: result.IsApproved,
			CreatedAt:  result.CreatedAt,
			UpdatedAt:  result.UpdatedAt,
		}
	}

	return &dto.ListReviewsResponse{
		Reviews: reviews,
		PaginationResponse: &sharedDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  totalItems,
			TotalPages:  (totalItems + limit - 1) / limit,
		},
	}, nil
}

func (s *service) GetProductRatingStats(ctx context.Context, input *dto.GetProductRatingStatsInput, md metadata.RequestMetadata) (*dto.GetProductRatingStatsResponse, error) {
	result, err := s.repository.GetProductRatingStats(ctx, &dto.GetProductRatingStatsParams{
		ProductId: input.ProductId,
	})
	if err != nil {
		if errors.Is(err, ErrReviewNotFound) {
			return nil, s.grpc.NotFound("Đánh giá không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy thống kê đánh giá")
	}

	return &dto.GetProductRatingStatsResponse{
		AverageRating: result.AverageRating,
		TotalReviews:  result.TotalReviews,
	}, nil
}

func (s *service) ApproveReview(ctx context.Context, input *dto.ApproveReviewInput, md metadata.RequestMetadata) (*dto.ApproveReviewResponse, error) {
	result, err := s.repository.ApproveReview(ctx, &dto.ApproveReviewParams{
		ReviewId: input.ReviewId,
	})
	if err != nil {
		if errors.Is(err, ErrReviewNotFound) {
			return nil, s.grpc.NotFound("Đánh giá không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi duyệt đánh giá")
	}

	return &dto.ApproveReviewResponse{
		Review: &dto.Review{
			ReviewId:   result.ReviewId,
			ProductId:  result.ProductId,
			UserId:     result.UserId,
			OrderId:    result.OrderId,
			Rating:     result.Rating,
			Comment:    result.Comment,
			Images:     result.Images,
			IsApproved: result.IsApproved,
			CreatedAt:  result.CreatedAt,
			UpdatedAt:  result.UpdatedAt,
		},
	}, nil
}

func (s *service) ModerateReview(ctx context.Context, input *dto.ModerateReviewInput, md metadata.RequestMetadata) (*dto.ModerateReviewResponse, error) {
	result, err := s.repository.ModerateReview(ctx, &dto.ModerateReviewParams{
		ReviewId: input.ReviewId,
		Approved: input.Approved,
	})
	if err != nil {
		if errors.Is(err, ErrReviewNotFound) {
			return nil, s.grpc.NotFound("Đánh giá không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi kiểm duyệt đánh giá")
	}

	return &dto.ModerateReviewResponse{
		Review: &dto.Review{
			ReviewId:   result.ReviewId,
			ProductId:  result.ProductId,
			UserId:     result.UserId,
			OrderId:    result.OrderId,
			Rating:     result.Rating,
			Comment:    result.Comment,
			Images:     result.Images,
			IsApproved: result.IsApproved,
			CreatedAt:  result.CreatedAt,
			UpdatedAt:  result.UpdatedAt,
		},
	}, nil
}

func (s *service) DeleteReview(ctx context.Context, input *dto.DeleteReviewInput, md metadata.RequestMetadata) error {
	err := s.repository.DeleteReview(ctx, &dto.DeleteReviewParams{
		ReviewId: input.ReviewId,
	})
	if err != nil {
		if errors.Is(err, ErrReviewNotFound) {
			return s.grpc.NotFound("Đánh giá không tồn tại")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi xoá đánh giá")
	}

	return nil
}
