package v1

import (
	"context"
	"errors"
	"strings"

	productDtoV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/product/v1/dto"
	"github.com/Baocq711/be-dacn/product-service/internal/domains/review/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	sharedDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
)

type ProductRepository interface {
	CheckProductExists(context.Context, *productDtoV1.CheckProductExistsParams) (bool, error)
}

type ServiceDeps struct {
	ReviewRepository  Repository
	ProductRepository ProductRepository

	Grpc *grpc.Error
}

type Service interface {
	CreateReview(context.Context, *dto.CreateReviewInput) (*dto.CreateReviewResponse, error)
	GetReviewById(context.Context, *dto.GetReviewByIdInput) (*dto.GetReviewResponse, error)
	ListReviewsByProductId(context.Context, *dto.ListReviewsByProductIdInput) (*dto.ListReviewsResponse, error)
	ListReviews(context.Context, *dto.ListReviewsInput) (*dto.ListReviewsResponse, error)
	GetProductRatingStats(context.Context, *dto.GetProductRatingStatsInput) (*dto.GetProductRatingStatsResponse, error)
	ApproveReview(context.Context, *dto.ApproveReviewInput) (*dto.ApproveReviewResponse, error)
	ModerateReview(context.Context, *dto.ModerateReviewInput) (*dto.ModerateReviewResponse, error)
	DeleteReview(context.Context, *dto.DeleteReviewInput) error
}

type service struct {
	reviewRepository  Repository
	productRepository ProductRepository

	grpc *grpc.Error
}

func NewService(deps ServiceDeps) Service {
	return &service{
		reviewRepository:  deps.ReviewRepository,
		productRepository: deps.ProductRepository,

		grpc: deps.Grpc,
	}
}

func (s *service) CreateReview(ctx context.Context, input *dto.CreateReviewInput) (*dto.CreateReviewResponse, error) {
	exists, err := s.productRepository.CheckProductExists(ctx, &productDtoV1.CheckProductExistsParams{ProductId: input.ProductId})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra sản phẩm tồn tại")
	}
	if !exists {
		return nil, s.grpc.NotFound("Sản phẩm không tồn tại")
	}

	alreadyReviewed, err := s.reviewRepository.CheckUserReviewedOrder(ctx, &dto.CheckUserReviewedOrderParams{
		UserId:  input.UserId,
		OrderId: input.OrderId,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra đã đánh giá")
	}
	if alreadyReviewed {
		return nil, s.grpc.AlreadyExists("Bạn đã đánh giá đơn hàng này rồi")
	}

	result, err := s.reviewRepository.CreateReview(ctx, &dto.CreateReviewParams{
		ProductId: input.ProductId,
		UserId:    input.UserId,
		OrderId:   input.OrderId,
		Rating:    &input.Rating,
		Comment:   input.Comment,
		Images:    input.Images,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi tạo đánh giá")
	}

	return &dto.CreateReviewResponse{Review: &dto.Review{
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
	}}, nil
}

func (s *service) GetReviewById(ctx context.Context, input *dto.GetReviewByIdInput) (*dto.GetReviewResponse, error) {
	result, err := s.reviewRepository.GetReviewById(ctx, &dto.GetReviewByIdParams{ReviewId: input.ReviewId})
	if err != nil {
		if errors.Is(err, ErrReviewNotFound) {
			return nil, s.grpc.NotFound("Đánh giá không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy đánh giá theo Id")
	}

	return &dto.GetReviewResponse{Review: &dto.Review{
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
	}}, nil
}

func (s *service) ListReviewsByProductId(ctx context.Context, input *dto.ListReviewsByProductIdInput) (*dto.ListReviewsResponse, error) {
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
		o := strings.ToLower(input.Order.String())
		order = &o
	}

	type reviewsResult struct {
		reviews []*dto.ListApprovedReviewsByProductIdResult
		err     error
	}
	type countResult struct {
		count int64
		err   error
	}

	reviewsChan := make(chan reviewsResult, 1)
	countChan := make(chan countResult, 1)

	go func() {
		reviews, err := s.reviewRepository.ListApprovedReviewsByProductId(ctx, &dto.ListApprovedReviewsByProductIdParams{
			ProductId: input.ProductId,
			OrderBy:   input.OrderBy,
			Order:     order,
			Offset:    offset,
			Limit:     limit,
		})
		reviewsChan <- reviewsResult{reviews: reviews, err: err}
	}()

	go func() {
		count, err := s.reviewRepository.CountApprovedReviewsByProductId(ctx, &dto.CountApprovedReviewsByProductIdParams{
			ProductId: input.ProductId,
		})
		countChan <- countResult{count: count, err: err}
	}()

	rResult := <-reviewsChan
	cResult := <-countChan

	if rResult.err != nil {
		return nil, s.grpc.MapDBToGRPC(rResult.err, "Lỗi khi lấy danh sách đánh giá")
	}
	if cResult.err != nil {
		return nil, s.grpc.MapDBToGRPC(cResult.err, "Lỗi khi đếm đánh giá")
	}

	reviews := make([]*dto.Review, len(rResult.reviews))
	for i, r := range rResult.reviews {
		reviews[i] = &dto.Review{
			ReviewId:   r.ReviewId,
			ProductId:  r.ProductId,
			UserId:     r.UserId,
			OrderId:    r.OrderId,
			Rating:     r.Rating,
			Comment:    r.Comment,
			Images:     r.Images,
			IsApproved: r.IsApproved,
			CreatedAt:  r.CreatedAt,
			UpdatedAt:  r.UpdatedAt,
		}
	}

	totalPages := (cResult.count + limit - 1) / limit

	return &dto.ListReviewsResponse{
		Reviews: reviews,
		PaginationResponse: &sharedDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  cResult.count,
			TotalPages:  totalPages,
		},
	}, nil
}

func (s *service) GetProductRatingStats(ctx context.Context, input *dto.GetProductRatingStatsInput) (*dto.GetProductRatingStatsResponse, error) {
	exists, err := s.productRepository.CheckProductExists(ctx, &productDtoV1.CheckProductExistsParams{ProductId: input.ProductId})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra sản phẩm tồn tại")
	}
	if !exists {
		return nil, s.grpc.NotFound("Sản phẩm không tồn tại")
	}

	result, err := s.reviewRepository.GetProductRatingStats(ctx, &dto.GetProductRatingStatsParams{
		ProductId: input.ProductId,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy thống kê đánh giá")
	}

	return &dto.GetProductRatingStatsResponse{
		AverageRating: result.AverageRating,
		TotalReviews:  result.TotalReviews,
	}, nil
}

func (s *service) ListReviews(ctx context.Context, input *dto.ListReviewsInput) (*dto.ListReviewsResponse, error) {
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
		o := strings.ToLower(input.Order.String())
		order = &o
	}

	type reviewsResult struct {
		reviews []*dto.ListReviewsResult
		err     error
	}
	type countResult struct {
		count int64
		err   error
	}

	reviewsChan := make(chan reviewsResult, 1)
	countChan := make(chan countResult, 1)

	go func() {
		reviews, err := s.reviewRepository.ListReviews(ctx, &dto.ListReviewsParams{
			ProductId:  input.ProductId,
			UserId:     input.UserId,
			IsApproved: input.IsApproved,
			Rating:     input.Rating,
			OrderBy:    input.OrderBy,
			Order:      order,
			Offset:     offset,
			Limit:      limit,
		})
		reviewsChan <- reviewsResult{reviews: reviews, err: err}
	}()

	go func() {
		count, err := s.reviewRepository.CountReviews(ctx, &dto.CountReviewsParams{
			ProductId:  input.ProductId,
			UserId:     input.UserId,
			IsApproved: input.IsApproved,
			Rating:     input.Rating,
		})
		countChan <- countResult{count: count, err: err}
	}()

	rResult := <-reviewsChan
	cResult := <-countChan

	if rResult.err != nil {
		return nil, s.grpc.MapDBToGRPC(rResult.err, "Lỗi khi lấy danh sách đánh giá")
	}
	if cResult.err != nil {
		return nil, s.grpc.MapDBToGRPC(cResult.err, "Lỗi khi đếm đánh giá")
	}

	reviews := make([]*dto.Review, len(rResult.reviews))
	for i, r := range rResult.reviews {
		reviews[i] = &dto.Review{
			ReviewId:   r.ReviewId,
			ProductId:  r.ProductId,
			UserId:     r.UserId,
			OrderId:    r.OrderId,
			Rating:     r.Rating,
			Comment:    r.Comment,
			Images:     r.Images,
			IsApproved: r.IsApproved,
			CreatedAt:  r.CreatedAt,
			UpdatedAt:  r.UpdatedAt,
		}
	}

	totalPages := (cResult.count + limit - 1) / limit

	return &dto.ListReviewsResponse{
		Reviews: reviews,
		PaginationResponse: &sharedDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  cResult.count,
			TotalPages:  totalPages,
		},
	}, nil
}

func (s *service) ApproveReview(ctx context.Context, input *dto.ApproveReviewInput) (*dto.ApproveReviewResponse, error) {
	result, err := s.reviewRepository.ApproveReview(ctx, &dto.ApproveReviewParams{ReviewId: input.ReviewId})
	if err != nil {
		if errors.Is(err, ErrReviewNotFound) {
			return nil, s.grpc.NotFound("Đánh giá không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi duyệt đánh giá")
	}

	return &dto.ApproveReviewResponse{Review: &dto.Review{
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
	}}, nil
}

func (s *service) ModerateReview(ctx context.Context, input *dto.ModerateReviewInput) (*dto.ModerateReviewResponse, error) {
	result, err := s.reviewRepository.ModerateReview(ctx, &dto.ModerateReviewParams{
		ReviewId: input.ReviewId,
		Approved: input.Approved,
	})
	if err != nil {
		if errors.Is(err, ErrReviewNotFound) {
			return nil, s.grpc.NotFound("Đánh giá không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi duyệt đánh giá")
	}

	return &dto.ModerateReviewResponse{Review: &dto.Review{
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
	}}, nil
}

func (s *service) DeleteReview(ctx context.Context, input *dto.DeleteReviewInput) error {
	_, err := s.reviewRepository.GetReviewById(ctx, &dto.GetReviewByIdParams{ReviewId: input.ReviewId})
	if err != nil {
		if errors.Is(err, ErrReviewNotFound) {
			return s.grpc.NotFound("Đánh giá không tồn tại")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi khi lấy đánh giá để xóa")
	}

	if err := s.reviewRepository.DeleteReview(ctx, &dto.DeleteReviewParams{ReviewId: input.ReviewId}); err != nil {
		return s.grpc.MapDBToGRPC(err, "Lỗi xóa đánh giá")
	}

	return nil
}
