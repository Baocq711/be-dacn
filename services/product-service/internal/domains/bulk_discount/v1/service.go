package v1

import (
	"context"
	"errors"
	"time"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/bulk_discount/v1/dto"
	bulkDiscountEnum "github.com/Baocq711/be-dacn/product-service/internal/domains/bulk_discount/v1/enum"
	promotionEnum "github.com/Baocq711/be-dacn/product-service/internal/domains/promotion/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type ServiceDeps struct {
	BulkDiscountRepository Repository
	Grpc                   *grpc.Error
}

type Service interface {
	CreateBulkDiscountTier(context.Context, *dto.CreateBulkDiscountTierInput) (*dto.CreateBulkDiscountTierResponse, error)
	UpdateBulkDiscountTier(context.Context, *dto.UpdateBulkDiscountTierInput) (*dto.UpdateBulkDiscountTierResponse, error)
	GetBulkDiscountTierById(context.Context, *dto.GetBulkDiscountTierByIdInput) (*dto.GetBulkDiscountTierByIdResponse, error)
	ListBulkDiscountTiers(context.Context, *dto.ListBulkDiscountTiersInput) (*dto.ListBulkDiscountTiersResponse, error)
	DeleteBulkDiscountTier(context.Context, *dto.DeleteBulkDiscountTierInput) error
	GetBulkDiscountTiersForProduct(context.Context, *dto.GetBulkDiscountTiersForProductInput) (*dto.GetBulkDiscountTiersForProductResponse, error)
	CalculateBulkDiscount(context.Context, *dto.CalculateBulkDiscountInput) (*dto.CalculateBulkDiscountResponse, error)
}

type service struct {
	repo Repository
	grpc *grpc.Error
}

func NewService(deps ServiceDeps) Service {
	return &service{
		repo: deps.BulkDiscountRepository,
		grpc: deps.Grpc,
	}
}

func (s *service) CreateBulkDiscountTier(ctx context.Context, input *dto.CreateBulkDiscountTierInput) (*dto.CreateBulkDiscountTierResponse, error) {
	result, err := s.repo.CreateBulkDiscountTier(ctx, &dto.CreateBulkDiscountTierParams{
		ProductId:     input.ProductId,
		CategoryId:    input.CategoryId,
		MinQuantity:   input.MinQuantity,
		DiscountType:  input.DiscountType,
		DiscountValue: input.DiscountValue,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi tạo bulk discount tier")
	}

	return &dto.CreateBulkDiscountTierResponse{
		BulkDiscountTier: resultToTier(result.BulkDiscountTierId, result.ProductId, result.CategoryId, result.MinQuantity, result.DiscountType, result.DiscountValue, result.IsActive, result.CreatedAt, result.UpdatedAt),
	}, nil
}

func (s *service) UpdateBulkDiscountTier(ctx context.Context, input *dto.UpdateBulkDiscountTierInput) (*dto.UpdateBulkDiscountTierResponse, error) {
	result, err := s.repo.UpdateBulkDiscountTier(ctx, &dto.UpdateBulkDiscountTierParams{
		BulkDiscountTierId: input.BulkDiscountTierId,
		MinQuantity:        input.MinQuantity,
		DiscountValue:      input.DiscountValue,
		IsActive:           input.IsActive,
	})
	if err != nil {
		if errors.Is(err, ErrBulkDiscountTierNotFound) {
			return nil, s.grpc.NotFound("Không tìm thấy bulk discount tier")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi cập nhật bulk discount tier")
	}

	return &dto.UpdateBulkDiscountTierResponse{
		BulkDiscountTier: resultToTier(result.BulkDiscountTierId, result.ProductId, result.CategoryId, result.MinQuantity, result.DiscountType, result.DiscountValue, result.IsActive, result.CreatedAt, result.UpdatedAt),
	}, nil
}

func (s *service) GetBulkDiscountTierById(ctx context.Context, input *dto.GetBulkDiscountTierByIdInput) (*dto.GetBulkDiscountTierByIdResponse, error) {
	result, err := s.repo.GetBulkDiscountTierById(ctx, &dto.GetBulkDiscountTierByIdParams{
		BulkDiscountTierId: input.BulkDiscountTierId,
	})
	if err != nil {
		if errors.Is(err, ErrBulkDiscountTierNotFound) {
			return nil, s.grpc.NotFound("Không tìm thấy bulk discount tier")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy bulk discount tier")
	}

	return &dto.GetBulkDiscountTierByIdResponse{
		BulkDiscountTier: resultToTier(result.BulkDiscountTierId, result.ProductId, result.CategoryId, result.MinQuantity, result.DiscountType, result.DiscountValue, result.IsActive, result.CreatedAt, result.UpdatedAt),
	}, nil
}

func (s *service) ListBulkDiscountTiers(ctx context.Context, input *dto.ListBulkDiscountTiersInput) (*dto.ListBulkDiscountTiersResponse, error) {
	if input.PaginationRequest == nil {
		input.PaginationRequest = &grpcDto.PaginationRequest{}
	}
	if input.PaginationRequest.Page == nil {
		input.PaginationRequest.Page = new(int64)
		*input.PaginationRequest.Page = 1
	}
	if input.PaginationRequest.Limit == nil {
		input.PaginationRequest.Limit = new(int64)
		*input.PaginationRequest.Limit = 10
	}
	page := max(1, *input.PaginationRequest.Page)
	limit := max(1, *input.PaginationRequest.Limit)
	offset := (page - 1) * limit

	type tiersResult struct {
		tiers []*dto.ListBulkDiscountTiersResult
		err   error
	}
	type countResult struct {
		count int64
		err   error
	}
	tiersChan := make(chan tiersResult, 1)
	countChan := make(chan countResult, 1)

	go func() {
		res, err := s.repo.ListBulkDiscountTiers(ctx, &dto.ListBulkDiscountTiersParams{
			ProductId:  input.ProductId,
			CategoryId: input.CategoryId,
			Offset:     offset,
			Limit:      limit,
		})
		tiersChan <- tiersResult{tiers: res, err: err}
	}()

	go func() {
		res, err := s.repo.CountBulkDiscountTiers(ctx, &dto.CountBulkDiscountTiersParams{
			ProductId:  input.ProductId,
			CategoryId: input.CategoryId,
		})
		countChan <- countResult{count: res, err: err}
	}()

	tResult := <-tiersChan
	cResult := <-countChan

	if tResult.err != nil {
		return nil, s.grpc.MapDBToGRPC(tResult.err, "Lỗi khi lấy danh sách bulk discount tiers")
	}
	if cResult.err != nil {
		return nil, s.grpc.MapDBToGRPC(cResult.err, "Lỗi khi đếm bulk discount tiers")
	}

	tierResponses := make([]*dto.BulkDiscountTier, len(tResult.tiers))
	for i, t := range tResult.tiers {
		tierResponses[i] = resultToTier(t.BulkDiscountTierId, t.ProductId, t.CategoryId, t.MinQuantity, t.DiscountType, t.DiscountValue, t.IsActive, t.CreatedAt, t.UpdatedAt)
	}

	return &dto.ListBulkDiscountTiersResponse{
		BulkDiscountTiers: tierResponses,
		PaginationResponse: &grpcDto.PaginationResponse{
			TotalItems:  cResult.count,
			CurrentPage: page,
			PageSize:    limit,
			TotalPages:  (cResult.count + limit - 1) / limit,
		},
	}, nil
}

func (s *service) DeleteBulkDiscountTier(ctx context.Context, input *dto.DeleteBulkDiscountTierInput) error {
	err := s.repo.DeleteBulkDiscountTier(ctx, &dto.DeleteBulkDiscountTierParams{
		BulkDiscountTierId: input.BulkDiscountTierId,
	})
	if err != nil {
		return s.grpc.MapDBToGRPC(err, "Lỗi khi xoá bulk discount tier")
	}
	return nil
}

func (s *service) GetBulkDiscountTiersForProduct(ctx context.Context, input *dto.GetBulkDiscountTiersForProductInput) (*dto.GetBulkDiscountTiersForProductResponse, error) {
	results, err := s.repo.GetBulkDiscountTiersForProduct(ctx, &dto.GetBulkDiscountTiersForProductParams{
		ProductId: input.ProductId,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy bulk discount tiers cho sản phẩm")
	}

	tierResponses := make([]*dto.BulkDiscountTier, len(results))
	for i, r := range results {
		tierResponses[i] = resultToTier(r.BulkDiscountTierId, r.ProductId, r.CategoryId, r.MinQuantity, r.DiscountType, r.DiscountValue, r.IsActive, r.CreatedAt, r.UpdatedAt)
	}

	return &dto.GetBulkDiscountTiersForProductResponse{
		BulkDiscountTiers: tierResponses,
	}, nil
}

func (s *service) CalculateBulkDiscount(ctx context.Context, input *dto.CalculateBulkDiscountInput) (*dto.CalculateBulkDiscountResponse, error) {
	results := make([]*dto.BulkDiscountResult, len(input.Items))

	for i, item := range input.Items {
		tier, err := s.repo.GetBestBulkDiscountForProduct(ctx, &dto.GetBestBulkDiscountForProductParams{
			ProductId: item.ProductId,
			Quantity:  item.Quantity,
		})
		if err != nil {
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi tính bulk discount")
		}

		var discountAmount int64
		if tier != nil {
			discountAmount = calculateDiscount(tier.DiscountType, tier.DiscountValue, item.UnitPrice, item.Quantity)
		}

		results[i] = &dto.BulkDiscountResult{
			ProductId:      item.ProductId.String(),
			DiscountAmount: discountAmount,
		}
	}

	return &dto.CalculateBulkDiscountResponse{
		Results: results,
	}, nil
}

func resultToTier(
	tierId uuid.UUID,
	productId *uuid.UUID,
	categoryId *uuid.UUID,
	minQuantity int64,
	discountType promotionEnum.DiscountType,
	discountValue int64,
	isActive bool,
	createdAt time.Time,
	updatedAt time.Time,
) *dto.BulkDiscountTier {
	return &dto.BulkDiscountTier{
		BulkDiscountTierId: tierId.String(),
		TargetType:         bulkDiscountTargetType(productId, categoryId),
		ProductId:          uuidPtrToStringPtr(productId),
		CategoryId:         uuidPtrToStringPtr(categoryId),
		MinQuantity:        minQuantity,
		DiscountType:       discountType,
		DiscountValue:      discountValue,
		IsActive:           isActive,
		CreatedAt:          &createdAt,
		UpdatedAt:          &updatedAt,
	}
}

func bulkDiscountTargetType(productId *uuid.UUID, categoryId *uuid.UUID) bulkDiscountEnum.BulkDiscountTargetType {
	if productId != nil {
		return bulkDiscountEnum.BulkDiscountTargetTypePRODUCT
	}
	if categoryId != nil {
		return bulkDiscountEnum.BulkDiscountTargetTypeCATEGORY
	}
	return bulkDiscountEnum.BulkDiscountTargetTypeUNSPECIFIED
}

func uuidPtrToStringPtr(id *uuid.UUID) *string {
	if id == nil {
		return nil
	}
	value := id.String()
	return &value
}

func calculateDiscount(discountType promotionEnum.DiscountType, discountValue int64, unitPrice int64, quantity int64) int64 {
	totalPrice := unitPrice * quantity
	switch discountType {
	case promotionEnum.DiscountType_PERCENTAGE:
		return totalPrice * discountValue / 100
	case promotionEnum.DiscountType_FIXED_AMOUNT:
		discount := discountValue * quantity
		if discount > totalPrice {
			return totalPrice
		}
		return discount
	default:
		return 0
	}
}
