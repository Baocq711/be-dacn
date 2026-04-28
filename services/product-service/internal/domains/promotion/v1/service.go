package v1

import (
	"context"
	"errors"
	"time"

	"github.com/Baocq711/be-dacn/product-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/product-service/internal/domains/promotion/v1/dto"
	"github.com/Baocq711/be-dacn/product-service/internal/domains/promotion/v1/enum"
	"github.com/Baocq711/be-dacn/product-service/internal/platform/db"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	sharedDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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
	CreatePromotion(context.Context, *dto.CreatePromotionInput) (*dto.CreatePromotionResponse, error)
	UpdatePromotion(context.Context, *dto.UpdatePromotionInput) (*dto.UpdatePromotionResponse, error)
	GetPromotionById(context.Context, *dto.GetPromotionByIdInput) (*dto.GetPromotionByIdResponse, error)
	ListPromotions(context.Context, *dto.ListPromotionsInput) (*dto.ListPromotionsResponse, error)
	DeletePromotion(context.Context, *dto.DeletePromotionInput) error
	GetPromotionUsageStats(context.Context, *dto.GetPromotionUsageStatsInput) (*dto.GetPromotionUsageStatsResponse, error)
	GetActivePromotions(context.Context, *dto.GetActivePromotionsInput) (*dto.GetActivePromotionsResponse, error)
	ValidatePromotion(context.Context, *dto.ValidatePromotionInput) (*dto.ValidatePromotionResponse, error)
	RecordPromotionUsage(context.Context, *dto.RecordPromotionUsageInput) error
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

func (s *service) CreatePromotion(ctx context.Context, input *dto.CreatePromotionInput) (*dto.CreatePromotionResponse, error) {
	if !input.EndDate.After(input.StartDate) {
		return nil, status.Error(codes.InvalidArgument, "Thời gian kết thúc phải sau thời gian bắt đầu")
	}

	if input.DiscountType == enum.DiscountType_PERCENTAGE && input.DiscountValue > 100 {
		return nil, status.Error(codes.InvalidArgument, "Giá trị giảm giá phần trăm không được lớn hơn 100")
	}

	var promotion *dto.CreatePromotionResult
	var productIds []uuid.UUID
	var categoryIds []uuid.UUID

	err := s.tx.ExecTx(ctx, func(q sqlc.Querier) error {
		repository := NewRepository(q, s.repositoryMapper)

		var txErr error
		promotion, txErr = repository.CreatePromotion(ctx, &dto.CreatePromotionParams{
			Name:              input.Name,
			Description:       input.Description,
			DiscountType:      input.DiscountType,
			DiscountValue:     input.DiscountValue,
			TargetType:        input.TargetType,
			CouponCode:        input.CouponCode,
			MinOrderAmount:    input.MinOrderAmount,
			MaxDiscountAmount: input.MaxDiscountAmount,
			UsageLimit:        input.UsageLimit,
			PerUserLimit:      input.PerUserLimit,
			StartDate:         input.StartDate,
			EndDate:           input.EndDate,
		})
		if txErr != nil {
			return txErr
		}

		for _, productId := range input.ProductIds {
			if txErr = repository.AddPromotionProduct(ctx, &dto.AddPromotionProductParams{
				PromotionId: promotion.PromotionId,
				ProductId:   productId,
			}); txErr != nil {
				return txErr
			}
		}

		for _, categoryId := range input.CategoryIds {
			if txErr = repository.AddPromotionCategory(ctx, &dto.AddPromotionCategoryParams{
				PromotionId: promotion.PromotionId,
				CategoryId:  categoryId,
			}); txErr != nil {
				return txErr
			}
		}

		productIds = input.ProductIds
		categoryIds = input.CategoryIds

		return nil
	})
	if err != nil {
		return nil, s.mapError(err, "Lỗi tạo khuyến mãi")
	}

	return &dto.CreatePromotionResponse{
		Promotion: &dto.Promotion{
			PromotionId:       promotion.PromotionId,
			Name:              promotion.Name,
			Description:       promotion.Description,
			DiscountType:      promotion.DiscountType,
			DiscountValue:     promotion.DiscountValue,
			TargetType:        promotion.TargetType,
			CouponCode:        promotion.CouponCode,
			MinOrderAmount:    promotion.MinOrderAmount,
			MaxDiscountAmount: promotion.MaxDiscountAmount,
			UsageLimit:        promotion.UsageLimit,
			PerUserLimit:      promotion.PerUserLimit,
			UsageCount:        promotion.UsageCount,
			StartDate:         promotion.StartDate,
			EndDate:           promotion.EndDate,
			IsActive:          promotion.IsActive,
			CreatedAt:         promotion.CreatedAt,
			UpdatedAt:         promotion.UpdatedAt,
			ProductIds:        uuidListToStrings(productIds),
			CategoryIds:       uuidListToStrings(categoryIds),
		},
	}, nil
}

func (s *service) UpdatePromotion(ctx context.Context, input *dto.UpdatePromotionInput) (*dto.UpdatePromotionResponse, error) {
	if input.Name == nil &&
		input.Description == nil &&
		input.DiscountValue == nil &&
		input.MinOrderAmount == nil &&
		input.MaxDiscountAmount == nil &&
		input.UsageLimit == nil &&
		input.PerUserLimit == nil &&
		input.StartDate == nil &&
		input.EndDate == nil &&
		input.IsActive == nil &&
		input.ProductIds == nil &&
		input.CategoryIds == nil {
		return nil, status.Error(codes.InvalidArgument, "Cần cung cấp ít nhất một trường để cập nhật khuyến mãi")
	}

	if input.DiscountValue != nil && *input.DiscountValue <= 0 {
		return nil, status.Error(codes.InvalidArgument, "Giá trị giảm giá phải lớn hơn 0")
	}

	existing, err := s.repository.GetPromotionById(ctx, &dto.GetPromotionByIdParams{
		PromotionId: input.PromotionId,
	})
	if err != nil {
		return nil, s.mapError(err, "Lỗi khi lấy khuyến mãi để cập nhật")
	}

	effectiveStartDate := existing.StartDate
	effectiveEndDate := existing.EndDate

	if input.StartDate != nil {
		effectiveStartDate = *input.StartDate
	}
	if input.EndDate != nil {
		effectiveEndDate = *input.EndDate
	}
	if !effectiveEndDate.After(effectiveStartDate) {
		return nil, status.Error(codes.InvalidArgument, "Thời gian kết thúc phải sau thời gian bắt đầu")
	}

	if input.DiscountValue != nil && existing.DiscountType == enum.DiscountType_PERCENTAGE && *input.DiscountValue > 100 {
		return nil, status.Error(codes.InvalidArgument, "Giá trị giảm giá phần trăm không được lớn hơn 100")
	}

	var promotion *dto.UpdatePromotionResult

	err = s.tx.ExecTx(ctx, func(q sqlc.Querier) error {
		repository := NewRepository(q, s.repositoryMapper)

		var txErr error
		promotion, txErr = repository.UpdatePromotion(ctx, &dto.UpdatePromotionParams{
			PromotionId:       input.PromotionId,
			Name:              input.Name,
			Description:       input.Description,
			DiscountValue:     input.DiscountValue,
			MinOrderAmount:    input.MinOrderAmount,
			MaxDiscountAmount: input.MaxDiscountAmount,
			UsageLimit:        input.UsageLimit,
			PerUserLimit:      input.PerUserLimit,
			StartDate:         input.StartDate,
			EndDate:           input.EndDate,
			IsActive:          input.IsActive,
		})
		if txErr != nil {
			return txErr
		}

		if input.ProductIds != nil {
			if txErr = repository.RemovePromotionProducts(ctx, &dto.RemovePromotionProductsParams{
				PromotionId: input.PromotionId,
			}); txErr != nil {
				return txErr
			}

			for _, productId := range input.ProductIds {
				if txErr = repository.AddPromotionProduct(ctx, &dto.AddPromotionProductParams{
					PromotionId: input.PromotionId,
					ProductId:   productId,
				}); txErr != nil {
					return txErr
				}
			}
		}

		if input.CategoryIds != nil {
			if txErr = repository.RemovePromotionCategories(ctx, &dto.RemovePromotionCategoriesParams{
				PromotionId: input.PromotionId,
			}); txErr != nil {
				return txErr
			}

			for _, categoryId := range input.CategoryIds {
				if txErr = repository.AddPromotionCategory(ctx, &dto.AddPromotionCategoryParams{
					PromotionId: input.PromotionId,
					CategoryId:  categoryId,
				}); txErr != nil {
					return txErr
				}
			}
		}

		return nil
	})
	if err != nil {
		return nil, s.mapError(err, "Lỗi cập nhật khuyến mãi")
	}

	productIds, categoryIds, err := s.loadPromotionTargets(ctx, input.PromotionId)
	if err != nil {
		return nil, err
	}

	return &dto.UpdatePromotionResponse{
		Promotion: &dto.Promotion{
			PromotionId:       promotion.PromotionId,
			Name:              promotion.Name,
			Description:       promotion.Description,
			DiscountType:      promotion.DiscountType,
			DiscountValue:     promotion.DiscountValue,
			TargetType:        promotion.TargetType,
			CouponCode:        promotion.CouponCode,
			MinOrderAmount:    promotion.MinOrderAmount,
			MaxDiscountAmount: promotion.MaxDiscountAmount,
			UsageLimit:        promotion.UsageLimit,
			PerUserLimit:      promotion.PerUserLimit,
			UsageCount:        promotion.UsageCount,
			StartDate:         promotion.StartDate,
			EndDate:           promotion.EndDate,
			IsActive:          promotion.IsActive,
			CreatedAt:         promotion.CreatedAt,
			UpdatedAt:         promotion.UpdatedAt,
			ProductIds:        uuidListToStrings(productIds),
			CategoryIds:       uuidListToStrings(categoryIds),
		},
	}, nil
}

func (s *service) GetPromotionById(ctx context.Context, input *dto.GetPromotionByIdInput) (*dto.GetPromotionByIdResponse, error) {
	result, err := s.repository.GetPromotionById(ctx, &dto.GetPromotionByIdParams{
		PromotionId: input.PromotionId,
	})
	if err != nil {
		return nil, s.mapError(err, "Lỗi khi lấy khuyến mãi")
	}

	productIds, categoryIds, err := s.loadPromotionTargets(ctx, input.PromotionId)
	if err != nil {
		return nil, err
	}

	return &dto.GetPromotionByIdResponse{
		Promotion: &dto.Promotion{
			PromotionId:       result.PromotionId,
			Name:              result.Name,
			Description:       result.Description,
			DiscountType:      result.DiscountType,
			DiscountValue:     result.DiscountValue,
			TargetType:        result.TargetType,
			CouponCode:        result.CouponCode,
			MinOrderAmount:    result.MinOrderAmount,
			MaxDiscountAmount: result.MaxDiscountAmount,
			UsageLimit:        result.UsageLimit,
			PerUserLimit:      result.PerUserLimit,
			UsageCount:        result.UsageCount,
			StartDate:         result.StartDate,
			EndDate:           result.EndDate,
			IsActive:          result.IsActive,
			CreatedAt:         result.CreatedAt,
			UpdatedAt:         result.UpdatedAt,
			ProductIds:        uuidListToStrings(productIds),
			CategoryIds:       uuidListToStrings(categoryIds),
		},
	}, nil
}

func (s *service) ListPromotions(ctx context.Context, input *dto.ListPromotionsInput) (*dto.ListPromotionsResponse, error) {
	page := defaultPage
	limit := defaultLimit
	var search *string

	if input.PaginationRequest != nil {
		if input.PaginationRequest.Page != nil && *input.PaginationRequest.Page > 0 {
			page = *input.PaginationRequest.Page
		}
		if input.PaginationRequest.Limit != nil && *input.PaginationRequest.Limit > 0 {
			limit = *input.PaginationRequest.Limit
		}
		search = input.PaginationRequest.Search
	}

	if limit == 0 {
		limit = defaultLimit
	}

	offset := (page - 1) * limit

	promotions, err := s.repository.ListPromotions(ctx, &dto.ListPromotionsParams{
		Search:     search,
		IsActive:   input.IsActive,
		TargetType: input.TargetType,
		Offset:     offset,
		Limit:      limit,
	})
	if err != nil {
		return nil, s.mapError(err, "Lỗi khi lấy danh sách khuyến mãi")
	}

	count, err := s.repository.CountPromotions(ctx, &dto.CountPromotionsParams{
		Search:     search,
		IsActive:   input.IsActive,
		TargetType: input.TargetType,
	})
	if err != nil {
		return nil, s.mapError(err, "Lỗi khi đếm khuyến mãi")
	}

	items := make([]*dto.Promotion, len(promotions))
	for i, promotion := range promotions {
		items[i] = &dto.Promotion{
			PromotionId:       promotion.PromotionId,
			Name:              promotion.Name,
			Description:       promotion.Description,
			DiscountType:      promotion.DiscountType,
			DiscountValue:     promotion.DiscountValue,
			TargetType:        promotion.TargetType,
			CouponCode:        promotion.CouponCode,
			MinOrderAmount:    promotion.MinOrderAmount,
			MaxDiscountAmount: promotion.MaxDiscountAmount,
			UsageLimit:        promotion.UsageLimit,
			PerUserLimit:      promotion.PerUserLimit,
			UsageCount:        promotion.UsageCount,
			StartDate:         promotion.StartDate,
			EndDate:           promotion.EndDate,
			IsActive:          promotion.IsActive,
			CreatedAt:         promotion.CreatedAt,
			UpdatedAt:         promotion.UpdatedAt,
		}
	}

	return &dto.ListPromotionsResponse{
		Promotions: items,
		PaginationResponse: &sharedDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  count,
			TotalPages:  (count + limit - 1) / limit,
		},
	}, nil
}

func (s *service) DeletePromotion(ctx context.Context, input *dto.DeletePromotionInput) error {
	err := s.repository.DeletePromotion(ctx, &dto.DeletePromotionParams{
		PromotionId: input.PromotionId,
	})
	if err != nil {
		return s.mapError(err, "Lỗi xóa khuyến mãi")
	}

	return nil
}

func (s *service) GetPromotionUsageStats(ctx context.Context, input *dto.GetPromotionUsageStatsInput) (*dto.GetPromotionUsageStatsResponse, error) {
	_, err := s.repository.GetPromotionById(ctx, &dto.GetPromotionByIdParams{
		PromotionId: input.PromotionId,
	})
	if err != nil {
		return nil, s.mapError(err, "Lỗi khi lấy khuyến mãi")
	}

	stats, err := s.repository.GetPromotionUsageStats(ctx, &dto.GetPromotionUsageStatsParams{
		PromotionId: input.PromotionId,
	})
	if err != nil {
		return nil, s.mapError(err, "Lỗi lấy thống kê sử dụng khuyến mãi")
	}

	usages, err := s.repository.ListRecentPromotionUsages(ctx, &dto.ListRecentPromotionUsagesParams{
		PromotionId: input.PromotionId,
	})
	if err != nil {
		return nil, s.mapError(err, "Lỗi lấy lịch sử sử dụng khuyến mãi")
	}

	recentUsages := make([]*dto.PromotionUsageItem, len(usages))
	for i, usage := range usages {
		recentUsages[i] = &dto.PromotionUsageItem{
			UsageId:        usage.UsageId,
			PromotionId:    usage.PromotionId,
			UserId:         usage.UserId,
			OrderId:        usage.OrderId,
			DiscountAmount: usage.DiscountAmount,
			CreatedAt:      usage.CreatedAt,
		}
	}

	return &dto.GetPromotionUsageStatsResponse{
		TotalUses:     stats.TotalUses,
		TotalDiscount: stats.TotalDiscount,
		RecentUsages:  recentUsages,
	}, nil
}

func (s *service) GetActivePromotions(ctx context.Context, input *dto.GetActivePromotionsInput) (*dto.GetActivePromotionsResponse, error) {
	var promotions []*dto.Promotion

	if input.ProductId != nil {
		results, err := s.repository.GetActivePromotionsByProductId(ctx, &dto.GetActivePromotionsByProductIdParams{
			ProductId: *input.ProductId,
		})
		if err != nil {
			return nil, s.mapError(err, "Lỗi lấy khuyến mãi theo sản phẩm")
		}

		promotions = make([]*dto.Promotion, len(results))
		for i, result := range results {
			promotions[i] = &dto.Promotion{
				PromotionId:       result.PromotionId,
				Name:              result.Name,
				Description:       result.Description,
				DiscountType:      result.DiscountType,
				DiscountValue:     result.DiscountValue,
				TargetType:        result.TargetType,
				CouponCode:        result.CouponCode,
				MinOrderAmount:    result.MinOrderAmount,
				MaxDiscountAmount: result.MaxDiscountAmount,
				UsageLimit:        result.UsageLimit,
				PerUserLimit:      result.PerUserLimit,
				UsageCount:        result.UsageCount,
				StartDate:         result.StartDate,
				EndDate:           result.EndDate,
				IsActive:          result.IsActive,
				CreatedAt:         result.CreatedAt,
				UpdatedAt:         result.UpdatedAt,
			}
		}
	} else {
		results, err := s.repository.GetActivePromotions(ctx)
		if err != nil {
			return nil, s.mapError(err, "Lỗi lấy khuyến mãi đang hoạt động")
		}

		promotions = make([]*dto.Promotion, len(results))
		for i, result := range results {
			promotions[i] = &dto.Promotion{
				PromotionId:       result.PromotionId,
				Name:              result.Name,
				Description:       result.Description,
				DiscountType:      result.DiscountType,
				DiscountValue:     result.DiscountValue,
				TargetType:        result.TargetType,
				CouponCode:        result.CouponCode,
				MinOrderAmount:    result.MinOrderAmount,
				MaxDiscountAmount: result.MaxDiscountAmount,
				UsageLimit:        result.UsageLimit,
				PerUserLimit:      result.PerUserLimit,
				UsageCount:        result.UsageCount,
				StartDate:         result.StartDate,
				EndDate:           result.EndDate,
				IsActive:          result.IsActive,
				CreatedAt:         result.CreatedAt,
				UpdatedAt:         result.UpdatedAt,
			}
		}
	}

	return &dto.GetActivePromotionsResponse{
		Promotions: promotions,
	}, nil
}

func (s *service) ValidatePromotion(ctx context.Context, input *dto.ValidatePromotionInput) (*dto.ValidatePromotionResponse, error) {
	promotion, err := s.resolvePromotion(ctx, input)
	if err != nil {
		return nil, err
	}
	if promotion == nil {
		return &dto.ValidatePromotionResponse{
			Valid:   false,
			Message: "Cần cung cấp mã coupon hoặc Id khuyến mãi",
		}, nil
	}

	promotionId := promotion.PromotionId.String()

	if !promotion.IsActive {
		return &dto.ValidatePromotionResponse{
			Valid:       false,
			PromotionId: promotionId,
			Message:     "Khuyến mãi đã tắt",
		}, nil
	}

	now := time.Now()
	if now.Before(promotion.StartDate) || now.After(promotion.EndDate) {
		return &dto.ValidatePromotionResponse{
			Valid:       false,
			PromotionId: promotionId,
			Message:     "Khuyến mãi đã hết hạn hoặc chưa bắt đầu",
		}, nil
	}

	if promotion.UsageLimit != nil && promotion.UsageCount >= *promotion.UsageLimit {
		return &dto.ValidatePromotionResponse{
			Valid:       false,
			PromotionId: promotionId,
			Message:     "Khuyến mãi đã hết lượt sử dụng",
		}, nil
	}

	if promotion.PerUserLimit != nil {
		userUsageCount, err := s.repository.CountUserPromotionUsages(ctx, &dto.CountUserPromotionUsagesParams{
			PromotionId: promotion.PromotionId,
			UserId:      input.UserId,
		})
		if err != nil {
			return nil, s.mapError(err, "Lỗi kiểm tra giới hạn sử dụng của người dùng")
		}

		if userUsageCount >= *promotion.PerUserLimit {
			return &dto.ValidatePromotionResponse{
				Valid:       false,
				PromotionId: promotionId,
				Message:     "Bạn đã sử dụng hết lượt cho khuyến mãi này",
			}, nil
		}
	}

	orderAmount := calculateOrderAmount(input.Items)
	if orderAmount < promotion.MinOrderAmount {
		return &dto.ValidatePromotionResponse{
			Valid:       false,
			PromotionId: promotionId,
			Message:     "Giá trị đơn hàng chưa đạt mức tối thiểu",
		}, nil
	}

	applies, err := s.promotionApplies(ctx, promotion, input.Items)
	if err != nil {
		return nil, err
	}
	if !applies {
		return &dto.ValidatePromotionResponse{
			Valid:       false,
			PromotionId: promotionId,
			Message:     "Khuyến mãi không áp dụng cho sản phẩm này",
		}, nil
	}

	return &dto.ValidatePromotionResponse{
		Valid:          true,
		PromotionId:    promotionId,
		DiscountAmount: calculatePromotionDiscount(promotion, orderAmount),
		Message:        "Khuyến mãi hợp lệ",
	}, nil
}

func (s *service) RecordPromotionUsage(ctx context.Context, input *dto.RecordPromotionUsageInput) error {
	err := s.tx.ExecTx(ctx, func(q sqlc.Querier) error {
		repository := NewRepository(q, s.repositoryMapper)

		_, txErr := repository.CreatePromotionUsage(ctx, &dto.CreatePromotionUsageParams{
			PromotionId:    input.PromotionId,
			UserId:         input.UserId,
			OrderId:        input.OrderId,
			DiscountAmount: input.DiscountAmount,
		})
		if txErr != nil {
			return txErr
		}

		return repository.IncrementPromotionUsageCount(ctx, &dto.IncrementPromotionUsageCountParams{
			PromotionId: input.PromotionId,
		})
	})
	if err != nil {
		return s.mapError(err, "Lỗi ghi nhận sử dụng khuyến mãi")
	}

	return nil
}

func (s *service) resolvePromotion(ctx context.Context, input *dto.ValidatePromotionInput) (*dto.GetPromotionByIdResult, error) {
	if input.CouponCode != nil {
		couponResult, err := s.repository.GetPromotionByCouponCode(ctx, &dto.GetPromotionByCouponCodeParams{
			CouponCode: input.CouponCode,
		})
		if err != nil {
			if errors.Is(err, ErrPromotionNotFound) {
				return nil, nil
			}
			return nil, s.mapError(err, "Lỗi tìm khuyến mãi theo mã coupon")
		}

		return &dto.GetPromotionByIdResult{
			PromotionId:       couponResult.PromotionId,
			Name:              couponResult.Name,
			Description:       couponResult.Description,
			DiscountType:      couponResult.DiscountType,
			DiscountValue:     couponResult.DiscountValue,
			TargetType:        couponResult.TargetType,
			CouponCode:        couponResult.CouponCode,
			MinOrderAmount:    couponResult.MinOrderAmount,
			MaxDiscountAmount: couponResult.MaxDiscountAmount,
			UsageLimit:        couponResult.UsageLimit,
			PerUserLimit:      couponResult.PerUserLimit,
			UsageCount:        couponResult.UsageCount,
			StartDate:         couponResult.StartDate,
			EndDate:           couponResult.EndDate,
			IsActive:          couponResult.IsActive,
			CreatedAt:         couponResult.CreatedAt,
			UpdatedAt:         couponResult.UpdatedAt,
		}, nil
	}

	if input.PromotionId != nil {
		result, err := s.repository.GetPromotionById(ctx, &dto.GetPromotionByIdParams{
			PromotionId: *input.PromotionId,
		})
		if err != nil {
			if errors.Is(err, ErrPromotionNotFound) {
				return nil, nil
			}
			return nil, s.mapError(err, "Lỗi tìm khuyến mãi")
		}

		return result, nil
	}

	return nil, nil
}

func (s *service) promotionApplies(ctx context.Context, promotion *dto.GetPromotionByIdResult, items []*dto.ValidatePromotionItemInput) (bool, error) {
	if promotion.TargetType == enum.PromotionTargetType_ORDER {
		return true, nil
	}

	for _, item := range items {
		var (
			applies bool
			err     error
		)

		switch promotion.TargetType {
		case enum.PromotionTargetType_PRODUCT:
			applies, err = s.repository.CheckPromotionAppliesToProduct(ctx, &dto.CheckPromotionAppliesToProductParams{
				PromotionId: promotion.PromotionId,
				ProductId:   item.ProductId,
			})
		case enum.PromotionTargetType_CATEGORY:
			applies, err = s.repository.CheckPromotionAppliesToCategory(ctx, &dto.CheckPromotionAppliesToCategoryParams{
				PromotionId: promotion.PromotionId,
				ProductId:   item.ProductId,
			})
		default:
			return false, nil
		}

		if err != nil {
			return false, s.mapError(err, "Lỗi kiểm tra sản phẩm áp dụng")
		}

		if applies {
			return true, nil
		}
	}

	return false, nil
}

func (s *service) loadPromotionTargets(ctx context.Context, promotionId uuid.UUID) ([]uuid.UUID, []uuid.UUID, error) {
	productIds, err := s.repository.ListProductIdsByPromotionId(ctx, &dto.ListProductIdsByPromotionIdParams{
		PromotionId: promotionId,
	})
	if err != nil {
		return nil, nil, s.mapError(err, "Lỗi lấy danh sách sản phẩm của khuyến mãi")
	}

	categoryIds, err := s.repository.ListCategoryIdsByPromotionId(ctx, &dto.ListCategoryIdsByPromotionIdParams{
		PromotionId: promotionId,
	})
	if err != nil {
		return nil, nil, s.mapError(err, "Lỗi lấy danh sách danh mục của khuyến mãi")
	}

	return productIds, categoryIds, nil
}

func (s *service) mapError(err error, loggerMessage string) error {
	if errors.Is(err, ErrPromotionNotFound) {
		return s.grpc.NotFound("Khuyến mãi không tồn tại")
	}
	if errors.Is(err, ErrCouponCodeAlreadyExists) {
		return s.grpc.AlreadyExists("Mã coupon đã tồn tại")
	}
	if errors.Is(err, ErrPromotionExpired) {
		return s.grpc.FailedPrecondition("Khuyến mãi đã hết hạn")
	}
	if errors.Is(err, ErrPromotionInactive) {
		return s.grpc.FailedPrecondition("Khuyến mãi chưa được kích hoạt")
	}
	if errors.Is(err, ErrUsageLimitReached) {
		return s.grpc.FailedPrecondition("Khuyến mãi đã đạt giới hạn sử dụng")
	}
	if errors.Is(err, ErrMinOrderNotMet) {
		return s.grpc.FailedPrecondition("Đơn hàng chưa đạt giá trị tối thiểu")
	}
	if errors.Is(err, ErrProductNotApplicable) {
		return s.grpc.FailedPrecondition("Sản phẩm không áp dụng khuyến mãi này")
	}

	return s.grpc.MapDBToGRPC(err, loggerMessage)
}

func calculateOrderAmount(items []*dto.ValidatePromotionItemInput) int64 {
	var total int64
	for _, item := range items {
		total += item.Quantity * item.UnitPrice
	}

	return total
}

func calculatePromotionDiscount(promotion *dto.GetPromotionByIdResult, orderAmount int64) int64 {
	if promotion.DiscountType == enum.DiscountType_PERCENTAGE {
		discountAmount := orderAmount * promotion.DiscountValue / 100
		if promotion.MaxDiscountAmount != nil && discountAmount > *promotion.MaxDiscountAmount {
			return *promotion.MaxDiscountAmount
		}

		return discountAmount
	}

	if promotion.DiscountValue > orderAmount {
		return orderAmount
	}

	return promotion.DiscountValue
}

func uuidListToStrings(ids []uuid.UUID) []string {
	items := make([]string, len(ids))
	for i, id := range ids {
		items[i] = id.String()
	}

	return items
}
