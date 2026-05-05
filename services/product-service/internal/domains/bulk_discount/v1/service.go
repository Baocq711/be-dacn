package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/bulk_discount/v1/dto"
	bulkDiscountEnumV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/bulk_discount/v1/enum"
	promotionEnumV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/promotion/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
)

const (
	defaultPage  int64 = 1
	defaultLimit int64 = 10
)

type ServiceDeps struct {
	Repository Repository
	Grpc       *grpc.Error
}

type Service interface {
	CreateBulkDiscountTier(context.Context, *dto.CreateBulkDiscountTierInput, metadata.RequestMetadata) (*dto.CreateBulkDiscountTierResponse, error)
	UpdateBulkDiscountTier(context.Context, *dto.UpdateBulkDiscountTierInput, metadata.RequestMetadata) (*dto.UpdateBulkDiscountTierResponse, error)
	GetBulkDiscountTierById(context.Context, *dto.GetBulkDiscountTierByIdInput, metadata.RequestMetadata) (*dto.GetBulkDiscountTierByIdResponse, error)
	ListBulkDiscountTiers(context.Context, *dto.ListBulkDiscountTiersInput, metadata.RequestMetadata) (*dto.ListBulkDiscountTiersResponse, error)
	DeleteBulkDiscountTier(context.Context, *dto.DeleteBulkDiscountTierInput, metadata.RequestMetadata) error
	GetBulkDiscountTiersForProduct(context.Context, *dto.GetBulkDiscountTiersForProductInput, metadata.RequestMetadata) (*dto.GetBulkDiscountTiersForProductResponse, error)
	CalculateBulkDiscount(context.Context, *dto.CalculateBulkDiscountInput, metadata.RequestMetadata) (*dto.CalculateBulkDiscountResponse, error)
}

type service struct {
	repository Repository
	grpc       *grpc.Error
}

func NewService(deps ServiceDeps) Service {
	return &service{
		repository: deps.Repository,
		grpc:       deps.Grpc,
	}
}

func (s *service) CreateBulkDiscountTier(ctx context.Context, input *dto.CreateBulkDiscountTierInput, md metadata.RequestMetadata) (*dto.CreateBulkDiscountTierResponse, error) {
	if input.ProductId == nil && input.CategoryId == nil {
		return nil, s.grpc.InvalidArgument("Phải chọn sản phẩm hoặc danh mục để tạo bulk discount tier")
	}
	if input.ProductId != nil && input.CategoryId != nil {
		return nil, s.grpc.InvalidArgument("Chỉ được chọn một trong hai: sản phẩm hoặc danh mục")
	}

	result, err := s.repository.CreateBulkDiscountTier(ctx, &dto.CreateBulkDiscountTierParams{
		ProductId:     input.ProductId,
		CategoryId:    input.CategoryId,
		MinQuantity:   input.MinQuantity,
		DiscountType:  input.DiscountType,
		DiscountValue: input.DiscountValue,
	})
	if err != nil {
		if errors.Is(err, ErrBulkDiscountTierNotFound) {
			return nil, s.grpc.NotFound("Không tìm thấy bulk discount tier")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi tạo bulk discount tier")
	}

	targetType := bulkDiscountEnumV1.BulkDiscountTargetTypeUNSPECIFIED
	if result.ProductId != nil {
		targetType = bulkDiscountEnumV1.BulkDiscountTargetTypePRODUCT
	}
	if result.CategoryId != nil {
		targetType = bulkDiscountEnumV1.BulkDiscountTargetTypeCATEGORY
	}

	var productId *string
	if result.ProductId != nil {
		value := result.ProductId.String()
		productId = &value
	}

	var categoryId *string
	if result.CategoryId != nil {
		value := result.CategoryId.String()
		categoryId = &value
	}

	return &dto.CreateBulkDiscountTierResponse{
		BulkDiscountTier: &dto.BulkDiscountTier{
			BulkDiscountTierId: result.BulkDiscountTierId.String(),
			TargetType:         targetType,
			ProductId:          productId,
			CategoryId:         categoryId,
			MinQuantity:        result.MinQuantity,
			DiscountType:       result.DiscountType,
			DiscountValue:      result.DiscountValue,
			IsActive:           result.IsActive,
			CreatedAt:          &result.CreatedAt,
			UpdatedAt:          &result.UpdatedAt,
		},
	}, nil
}

func (s *service) UpdateBulkDiscountTier(ctx context.Context, input *dto.UpdateBulkDiscountTierInput, md metadata.RequestMetadata) (*dto.UpdateBulkDiscountTierResponse, error) {
	if input.MinQuantity == nil && input.DiscountValue == nil && input.IsActive == nil {
		return nil, s.grpc.InvalidArgument("Cần cung cấp ít nhất một trường để cập nhật bulk discount tier")
	}

	result, err := s.repository.UpdateBulkDiscountTier(ctx, &dto.UpdateBulkDiscountTierParams{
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

	targetType := bulkDiscountEnumV1.BulkDiscountTargetTypeUNSPECIFIED
	if result.ProductId != nil {
		targetType = bulkDiscountEnumV1.BulkDiscountTargetTypePRODUCT
	}
	if result.CategoryId != nil {
		targetType = bulkDiscountEnumV1.BulkDiscountTargetTypeCATEGORY
	}

	var productId *string
	if result.ProductId != nil {
		value := result.ProductId.String()
		productId = &value
	}

	var categoryId *string
	if result.CategoryId != nil {
		value := result.CategoryId.String()
		categoryId = &value
	}

	return &dto.UpdateBulkDiscountTierResponse{
		BulkDiscountTier: &dto.BulkDiscountTier{
			BulkDiscountTierId: result.BulkDiscountTierId.String(),
			TargetType:         targetType,
			ProductId:          productId,
			CategoryId:         categoryId,
			MinQuantity:        result.MinQuantity,
			DiscountType:       result.DiscountType,
			DiscountValue:      result.DiscountValue,
			IsActive:           result.IsActive,
			CreatedAt:          &result.CreatedAt,
			UpdatedAt:          &result.UpdatedAt,
		},
	}, nil
}

func (s *service) GetBulkDiscountTierById(ctx context.Context, input *dto.GetBulkDiscountTierByIdInput, md metadata.RequestMetadata) (*dto.GetBulkDiscountTierByIdResponse, error) {
	result, err := s.repository.GetBulkDiscountTierById(ctx, &dto.GetBulkDiscountTierByIdParams{
		BulkDiscountTierId: input.BulkDiscountTierId,
	})
	if err != nil {
		if errors.Is(err, ErrBulkDiscountTierNotFound) {
			return nil, s.grpc.NotFound("Không tìm thấy bulk discount tier")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy bulk discount tier")
	}

	targetType := bulkDiscountEnumV1.BulkDiscountTargetTypeUNSPECIFIED
	if result.ProductId != nil {
		targetType = bulkDiscountEnumV1.BulkDiscountTargetTypePRODUCT
	}
	if result.CategoryId != nil {
		targetType = bulkDiscountEnumV1.BulkDiscountTargetTypeCATEGORY
	}

	var productId *string
	if result.ProductId != nil {
		value := result.ProductId.String()
		productId = &value
	}

	var categoryId *string
	if result.CategoryId != nil {
		value := result.CategoryId.String()
		categoryId = &value
	}

	return &dto.GetBulkDiscountTierByIdResponse{
		BulkDiscountTier: &dto.BulkDiscountTier{
			BulkDiscountTierId: result.BulkDiscountTierId.String(),
			TargetType:         targetType,
			ProductId:          productId,
			CategoryId:         categoryId,
			MinQuantity:        result.MinQuantity,
			DiscountType:       result.DiscountType,
			DiscountValue:      result.DiscountValue,
			IsActive:           result.IsActive,
			CreatedAt:          &result.CreatedAt,
			UpdatedAt:          &result.UpdatedAt,
		},
	}, nil
}

func (s *service) ListBulkDiscountTiers(ctx context.Context, input *dto.ListBulkDiscountTiersInput, md metadata.RequestMetadata) (*dto.ListBulkDiscountTiersResponse, error) {
	page := defaultPage
	limit := defaultLimit

	if input.PaginationRequest != nil {
		if input.PaginationRequest.Page != nil && *input.PaginationRequest.Page > 0 {
			page = *input.PaginationRequest.Page
		}
		if input.PaginationRequest.Limit != nil && *input.PaginationRequest.Limit > 0 {
			limit = *input.PaginationRequest.Limit
		}
	}

	if limit == 0 {
		limit = defaultLimit
	}

	offset := (page - 1) * limit

	results, err := s.repository.ListBulkDiscountTiers(ctx, &dto.ListBulkDiscountTiersParams{
		ProductId:  input.ProductId,
		CategoryId: input.CategoryId,
		Offset:     offset,
		Limit:      limit,
	})
	if err != nil {
		if errors.Is(err, ErrBulkDiscountTierNotFound) {
			return nil, s.grpc.NotFound("Không tìm thấy bulk discount tier")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh sách bulk discount tiers")
	}

	totalItems, err := s.repository.CountBulkDiscountTiers(ctx, &dto.CountBulkDiscountTiersParams{
		ProductId:  input.ProductId,
		CategoryId: input.CategoryId,
	})
	if err != nil {
		if errors.Is(err, ErrBulkDiscountTierNotFound) {
			return nil, s.grpc.NotFound("Không tìm thấy bulk discount tier")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi đếm bulk discount tiers")
	}

	bulkDiscountTiers := make([]*dto.BulkDiscountTier, len(results))
	for i, result := range results {
		targetType := bulkDiscountEnumV1.BulkDiscountTargetTypeUNSPECIFIED
		if result.ProductId != nil {
			targetType = bulkDiscountEnumV1.BulkDiscountTargetTypePRODUCT
		}
		if result.CategoryId != nil {
			targetType = bulkDiscountEnumV1.BulkDiscountTargetTypeCATEGORY
		}

		var productId *string
		if result.ProductId != nil {
			value := result.ProductId.String()
			productId = &value
		}

		var categoryId *string
		if result.CategoryId != nil {
			value := result.CategoryId.String()
			categoryId = &value
		}

		bulkDiscountTiers[i] = &dto.BulkDiscountTier{
			BulkDiscountTierId: result.BulkDiscountTierId.String(),
			TargetType:         targetType,
			ProductId:          productId,
			CategoryId:         categoryId,
			MinQuantity:        result.MinQuantity,
			DiscountType:       result.DiscountType,
			DiscountValue:      result.DiscountValue,
			IsActive:           result.IsActive,
			CreatedAt:          &result.CreatedAt,
			UpdatedAt:          &result.UpdatedAt,
		}
	}

	return &dto.ListBulkDiscountTiersResponse{
		BulkDiscountTiers: bulkDiscountTiers,
		PaginationResponse: &grpcDto.PaginationResponse{
			TotalItems:  totalItems,
			CurrentPage: page,
			PageSize:    limit,
			TotalPages:  (totalItems + limit - 1) / limit,
		},
	}, nil
}

func (s *service) DeleteBulkDiscountTier(ctx context.Context, input *dto.DeleteBulkDiscountTierInput, md metadata.RequestMetadata) error {
	err := s.repository.DeleteBulkDiscountTier(ctx, &dto.DeleteBulkDiscountTierParams{
		BulkDiscountTierId: input.BulkDiscountTierId,
	})
	if err != nil {
		if errors.Is(err, ErrBulkDiscountTierNotFound) {
			return s.grpc.NotFound("Không tìm thấy bulk discount tier")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi khi xoá bulk discount tier")
	}

	return nil
}

func (s *service) GetBulkDiscountTiersForProduct(ctx context.Context, input *dto.GetBulkDiscountTiersForProductInput, md metadata.RequestMetadata) (*dto.GetBulkDiscountTiersForProductResponse, error) {
	results, err := s.repository.GetBulkDiscountTiersForProduct(ctx, &dto.GetBulkDiscountTiersForProductParams{
		ProductId: input.ProductId,
	})
	if err != nil {
		if errors.Is(err, ErrBulkDiscountTierNotFound) {
			return nil, s.grpc.NotFound("Không tìm thấy bulk discount tier")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy bulk discount tiers cho sản phẩm")
	}

	bulkDiscountTiers := make([]*dto.BulkDiscountTier, len(results))
	for i, result := range results {
		targetType := bulkDiscountEnumV1.BulkDiscountTargetTypeUNSPECIFIED
		if result.ProductId != nil {
			targetType = bulkDiscountEnumV1.BulkDiscountTargetTypePRODUCT
		}
		if result.CategoryId != nil {
			targetType = bulkDiscountEnumV1.BulkDiscountTargetTypeCATEGORY
		}

		var productId *string
		if result.ProductId != nil {
			value := result.ProductId.String()
			productId = &value
		}

		var categoryId *string
		if result.CategoryId != nil {
			value := result.CategoryId.String()
			categoryId = &value
		}

		bulkDiscountTiers[i] = &dto.BulkDiscountTier{
			BulkDiscountTierId: result.BulkDiscountTierId.String(),
			TargetType:         targetType,
			ProductId:          productId,
			CategoryId:         categoryId,
			MinQuantity:        result.MinQuantity,
			DiscountType:       result.DiscountType,
			DiscountValue:      result.DiscountValue,
			IsActive:           result.IsActive,
			CreatedAt:          &result.CreatedAt,
			UpdatedAt:          &result.UpdatedAt,
		}
	}

	return &dto.GetBulkDiscountTiersForProductResponse{
		BulkDiscountTiers: bulkDiscountTiers,
	}, nil
}

func (s *service) CalculateBulkDiscount(ctx context.Context, input *dto.CalculateBulkDiscountInput, md metadata.RequestMetadata) (*dto.CalculateBulkDiscountResponse, error) {
	results := make([]*dto.BulkDiscountResult, len(input.Items))

	for i, item := range input.Items {
		tier, err := s.repository.GetBestBulkDiscountForProduct(ctx, &dto.GetBestBulkDiscountForProductParams{
			ProductId: item.ProductId,
			Quantity:  item.Quantity,
		})
		if err != nil {
			if errors.Is(err, ErrBulkDiscountTierNotFound) {
				return nil, s.grpc.NotFound("Không tìm thấy bulk discount tier")
			}
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi tính bulk discount")
		}

		var discountAmount int64
		if tier != nil {
			totalPrice := item.UnitPrice * item.Quantity

			switch tier.DiscountType {
			case promotionEnumV1.DiscountType_PERCENTAGE:
				discountAmount = totalPrice * tier.DiscountValue / 100
			case promotionEnumV1.DiscountType_FIXED_AMOUNT:
				discountAmount = min(tier.DiscountValue*item.Quantity, totalPrice)
			default:
				discountAmount = 0
			}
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
