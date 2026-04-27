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
)

type ServiceDeps struct {
	PromotionRepository Repository
	Tx                  db.TxManager
	Grpc                *grpc.Error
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
	promotionRepository Repository
	tx                  db.TxManager
	grpc                *grpc.Error
}

func NewService(deps ServiceDeps) Service {
	return &service{
		promotionRepository: deps.PromotionRepository,
		tx:                  deps.Tx,
		grpc:                deps.Grpc,
	}
}

func (s *service) CreatePromotion(ctx context.Context, input *dto.CreatePromotionInput) (*dto.CreatePromotionResponse, error) {
	var promotion *dto.CreatePromotionResult
	var productIds []uuid.UUID
	var categoryIds []uuid.UUID

	err := s.tx.ExecTx(ctx, func(q sqlc.Querier) error {
		txRepo := NewRepository(q)

		var txErr error
		promotion, txErr = txRepo.CreatePromotion(ctx, &dto.CreatePromotionParams{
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

		if txErr = syncPromotionProducts(ctx, txRepo, promotion.PromotionId, input.ProductIds); txErr != nil {
			return txErr
		}
		if txErr = syncPromotionCategories(ctx, txRepo, promotion.PromotionId, input.CategoryIds); txErr != nil {
			return txErr
		}

		productIds = input.ProductIds
		categoryIds = input.CategoryIds
		return nil
	})
	if err != nil {
		if errors.Is(err, ErrCouponCodeAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Mã coupon đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi tạo khuyến mãi")
	}

	return &dto.CreatePromotionResponse{
		Promotion: promotionResultToResponse(promotion, productIds, categoryIds),
	}, nil
}

func (s *service) UpdatePromotion(ctx context.Context, input *dto.UpdatePromotionInput) (*dto.UpdatePromotionResponse, error) {
	_, err := s.promotionRepository.GetPromotionById(ctx, &dto.GetPromotionByIdParams{PromotionId: input.PromotionId})
	if err != nil {
		if errors.Is(err, ErrPromotionNotFound) {
			return nil, s.grpc.NotFound("Khuyến mãi không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy khuyến mãi để cập nhật")
	}

	var updateResult *dto.UpdatePromotionResult
	err = s.tx.ExecTx(ctx, func(q sqlc.Querier) error {
		txRepo := NewRepository(q)

		var txErr error
		updateResult, txErr = txRepo.UpdatePromotion(ctx, &dto.UpdatePromotionParams{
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
			if txErr = txRepo.RemovePromotionProducts(ctx, &dto.RemovePromotionProductsParams{PromotionId: input.PromotionId}); txErr != nil {
				return txErr
			}
			if txErr = syncPromotionProducts(ctx, txRepo, input.PromotionId, input.ProductIds); txErr != nil {
				return txErr
			}
		}
		if input.CategoryIds != nil {
			if txErr = txRepo.RemovePromotionCategories(ctx, &dto.RemovePromotionCategoriesParams{PromotionId: input.PromotionId}); txErr != nil {
				return txErr
			}
			if txErr = syncPromotionCategories(ctx, txRepo, input.PromotionId, input.CategoryIds); txErr != nil {
				return txErr
			}
		}

		return nil
	})
	if err != nil {
		if errors.Is(err, ErrPromotionNotFound) {
			return nil, s.grpc.NotFound("Khuyến mãi không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi cập nhật khuyến mãi")
	}

	productIds, categoryIds, err := s.loadPromotionTargets(ctx, input.PromotionId)
	if err != nil {
		return nil, err
	}

	return &dto.UpdatePromotionResponse{
		Promotion: updatePromotionResultToResponse(updateResult, productIds, categoryIds),
	}, nil
}

func (s *service) GetPromotionById(ctx context.Context, input *dto.GetPromotionByIdInput) (*dto.GetPromotionByIdResponse, error) {
	result, err := s.promotionRepository.GetPromotionById(ctx, &dto.GetPromotionByIdParams{PromotionId: input.PromotionId})
	if err != nil {
		if errors.Is(err, ErrPromotionNotFound) {
			return nil, s.grpc.NotFound("Khuyến mãi không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy khuyến mãi")
	}

	productIds, categoryIds, err := s.loadPromotionTargets(ctx, input.PromotionId)
	if err != nil {
		return nil, err
	}

	return &dto.GetPromotionByIdResponse{
		Promotion: getPromotionResultToResponse(result, productIds, categoryIds),
	}, nil
}

func (s *service) ListPromotions(ctx context.Context, input *dto.ListPromotionsInput) (*dto.ListPromotionsResponse, error) {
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

	promotions, err := s.promotionRepository.ListPromotions(ctx, &dto.ListPromotionsParams{
		Search:     input.Search,
		IsActive:   input.IsActive,
		TargetType: input.TargetType,
		Offset:     offset,
		Limit:      limit,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh sách khuyến mãi")
	}
	count, err := s.promotionRepository.CountPromotions(ctx, &dto.CountPromotionsParams{
		Search:     input.Search,
		IsActive:   input.IsActive,
		TargetType: input.TargetType,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi đếm khuyến mãi")
	}

	items := make([]*dto.Promotion, len(promotions))
	for i, p := range promotions {
		items[i] = listPromotionResultToResponse(p)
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
	_, err := s.promotionRepository.GetPromotionById(ctx, &dto.GetPromotionByIdParams{PromotionId: input.PromotionId})
	if err != nil {
		if errors.Is(err, ErrPromotionNotFound) {
			return s.grpc.NotFound("Khuyến mãi không tồn tại")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi khi lấy khuyến mãi để xóa")
	}
	if err := s.promotionRepository.DeletePromotion(ctx, &dto.DeletePromotionParams{PromotionId: input.PromotionId}); err != nil {
		return s.grpc.MapDBToGRPC(err, "Lỗi xóa khuyến mãi")
	}
	return nil
}

func (s *service) GetPromotionUsageStats(ctx context.Context, input *dto.GetPromotionUsageStatsInput) (*dto.GetPromotionUsageStatsResponse, error) {
	_, err := s.promotionRepository.GetPromotionById(ctx, &dto.GetPromotionByIdParams{PromotionId: input.PromotionId})
	if err != nil {
		if errors.Is(err, ErrPromotionNotFound) {
			return nil, s.grpc.NotFound("Khuyến mãi không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy khuyến mãi")
	}

	stats, err := s.promotionRepository.GetPromotionUsageStats(ctx, &dto.GetPromotionUsageStatsParams{PromotionId: input.PromotionId})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy thống kê sử dụng khuyến mãi")
	}
	usages, err := s.promotionRepository.ListRecentPromotionUsages(ctx, &dto.ListRecentPromotionUsagesParams{PromotionId: input.PromotionId})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy lịch sử sử dụng khuyến mãi")
	}

	recentUsages := make([]*dto.PromotionUsageItem, len(usages))
	for i, u := range usages {
		recentUsages[i] = &dto.PromotionUsageItem{
			UsageId:        u.UsageId,
			PromotionId:    u.PromotionId,
			UserId:         u.UserId,
			OrderId:        u.OrderId,
			DiscountAmount: u.DiscountAmount,
			CreatedAt:      u.CreatedAt,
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
		results, err := s.promotionRepository.GetActivePromotionsByProductId(ctx, &dto.GetActivePromotionsByProductIdParams{
			ProductId: *input.ProductId,
		})
		if err != nil {
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy khuyến mãi theo sản phẩm")
		}
		promotions = make([]*dto.Promotion, len(results))
		for i, r := range results {
			promotions[i] = activePromotionByProductResultToResponse(r)
		}
	} else {
		results, err := s.promotionRepository.GetActivePromotions(ctx)
		if err != nil {
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy khuyến mãi đang hoạt động")
		}
		promotions = make([]*dto.Promotion, len(results))
		for i, r := range results {
			promotions[i] = activePromotionResultToResponse(r)
		}
	}

	return &dto.GetActivePromotionsResponse{Promotions: promotions}, nil
}

func (s *service) ValidatePromotion(ctx context.Context, input *dto.ValidatePromotionInput) (*dto.ValidatePromotionResponse, error) {
	promotion, err := s.resolvePromotion(ctx, input)
	if err != nil {
		return nil, err
	}
	if promotion == nil {
		return &dto.ValidatePromotionResponse{Valid: false, Message: "Cần cung cấp mã coupon hoặc ID khuyến mãi"}, nil
	}

	promotionId := promotion.PromotionId.String()
	if !promotion.IsActive {
		return &dto.ValidatePromotionResponse{Valid: false, PromotionId: promotionId, Message: "Khuyến mãi đã tắt"}, nil
	}

	now := time.Now()
	if now.Before(promotion.StartDate) || now.After(promotion.EndDate) {
		return &dto.ValidatePromotionResponse{Valid: false, PromotionId: promotionId, Message: "Khuyến mãi đã hết hạn hoặc chưa bắt đầu"}, nil
	}
	if promotion.UsageLimit != nil && promotion.UsageCount >= *promotion.UsageLimit {
		return &dto.ValidatePromotionResponse{Valid: false, PromotionId: promotionId, Message: "Khuyến mãi đã hết lượt sử dụng"}, nil
	}
	if promotion.PerUserLimit != nil {
		userUsageCount, err := s.promotionRepository.CountUserPromotionUsages(ctx, &dto.CountUserPromotionUsagesParams{
			PromotionId: promotion.PromotionId,
			UserId:      input.UserId,
		})
		if err != nil {
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi kiểm tra giới hạn sử dụng của người dùng")
		}
		if userUsageCount >= *promotion.PerUserLimit {
			return &dto.ValidatePromotionResponse{Valid: false, PromotionId: promotionId, Message: "Bạn đã sử dụng hết lượt cho khuyến mãi này"}, nil
		}
	}

	orderAmount := calculateOrderAmount(input.Items)
	if orderAmount < promotion.MinOrderAmount {
		return &dto.ValidatePromotionResponse{Valid: false, PromotionId: promotionId, Message: "Giá trị đơn hàng chưa đạt mức tối thiểu"}, nil
	}

	applies, err := s.promotionApplies(ctx, promotion, input.Items)
	if err != nil {
		return nil, err
	}
	if !applies {
		return &dto.ValidatePromotionResponse{Valid: false, PromotionId: promotionId, Message: "Khuyến mãi không áp dụng cho sản phẩm này"}, nil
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
		txRepo := NewRepository(q)

		if _, txErr := txRepo.CreatePromotionUsage(ctx, &dto.CreatePromotionUsageParams{
			PromotionId:    input.PromotionId,
			UserId:         input.UserId,
			OrderId:        input.OrderId,
			DiscountAmount: input.DiscountAmount,
		}); txErr != nil {
			return txErr
		}

		return txRepo.IncrementPromotionUsageCount(ctx, &dto.IncrementPromotionUsageCountParams{
			PromotionId: input.PromotionId,
		})
	})
	if err != nil {
		return s.grpc.MapDBToGRPC(err, "Lỗi ghi nhận sử dụng khuyến mãi")
	}
	return nil
}

func (s *service) resolvePromotion(ctx context.Context, input *dto.ValidatePromotionInput) (*dto.GetPromotionByIdResult, error) {
	if input.CouponCode != nil {
		couponResult, err := s.promotionRepository.GetPromotionByCouponCode(ctx, &dto.GetPromotionByCouponCodeParams{CouponCode: input.CouponCode})
		if err != nil {
			if errors.Is(err, ErrPromotionNotFound) {
				return nil, nil
			}
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi tìm khuyến mãi theo mã coupon")
		}
		return couponPromotionToGetResult(couponResult), nil
	}
	if input.PromotionId != nil {
		result, err := s.promotionRepository.GetPromotionById(ctx, &dto.GetPromotionByIdParams{PromotionId: *input.PromotionId})
		if err != nil {
			if errors.Is(err, ErrPromotionNotFound) {
				return nil, nil
			}
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi tìm khuyến mãi")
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
			applies, err = s.promotionRepository.CheckPromotionAppliesToProduct(ctx, &dto.CheckPromotionAppliesToProductParams{
				PromotionId: promotion.PromotionId,
				ProductId:   item.ProductId,
			})
		case enum.PromotionTargetType_CATEGORY:
			applies, err = s.promotionRepository.CheckPromotionAppliesToCategory(ctx, &dto.CheckPromotionAppliesToCategoryParams{
				PromotionId: promotion.PromotionId,
				ProductId:   item.ProductId,
			})
		default:
			return false, nil
		}
		if err != nil {
			return false, s.grpc.MapDBToGRPC(err, "Lỗi kiểm tra sản phẩm áp dụng")
		}
		if applies {
			return true, nil
		}
	}
	return false, nil
}

func (s *service) loadPromotionTargets(ctx context.Context, promotionId uuid.UUID) ([]uuid.UUID, []uuid.UUID, error) {
	productIds, err := s.promotionRepository.ListProductIdsByPromotionId(ctx, &dto.ListProductIdsByPromotionIdParams{
		PromotionId: promotionId,
	})
	if err != nil {
		return nil, nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy danh sách sản phẩm của khuyến mãi")
	}
	categoryIds, err := s.promotionRepository.ListCategoryIdsByPromotionId(ctx, &dto.ListCategoryIdsByPromotionIdParams{
		PromotionId: promotionId,
	})
	if err != nil {
		return nil, nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy danh sách danh mục của khuyến mãi")
	}
	return productIds, categoryIds, nil
}

func syncPromotionProducts(ctx context.Context, repo Repository, promotionId uuid.UUID, productIds []uuid.UUID) error {
	for _, productId := range productIds {
		if err := repo.AddPromotionProduct(ctx, &dto.AddPromotionProductParams{
			PromotionId: promotionId,
			ProductId:   productId,
		}); err != nil {
			return err
		}
	}
	return nil
}

func syncPromotionCategories(ctx context.Context, repo Repository, promotionId uuid.UUID, categoryIds []uuid.UUID) error {
	for _, categoryId := range categoryIds {
		if err := repo.AddPromotionCategory(ctx, &dto.AddPromotionCategoryParams{
			PromotionId: promotionId,
			CategoryId:  categoryId,
		}); err != nil {
			return err
		}
	}
	return nil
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
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = id.String()
	}
	return out
}

func promotionResultToResponse(p *dto.CreatePromotionResult, productIds, categoryIds []uuid.UUID) *dto.Promotion {
	return &dto.Promotion{
		PromotionId:       p.PromotionId,
		Name:              p.Name,
		Description:       p.Description,
		DiscountType:      p.DiscountType,
		DiscountValue:     p.DiscountValue,
		TargetType:        p.TargetType,
		CouponCode:        p.CouponCode,
		MinOrderAmount:    p.MinOrderAmount,
		MaxDiscountAmount: p.MaxDiscountAmount,
		UsageLimit:        p.UsageLimit,
		PerUserLimit:      p.PerUserLimit,
		UsageCount:        p.UsageCount,
		StartDate:         p.StartDate,
		EndDate:           p.EndDate,
		IsActive:          p.IsActive,
		CreatedAt:         p.CreatedAt,
		UpdatedAt:         p.UpdatedAt,
		ProductIds:        uuidListToStrings(productIds),
		CategoryIds:       uuidListToStrings(categoryIds),
	}
}

func updatePromotionResultToResponse(p *dto.UpdatePromotionResult, productIds, categoryIds []uuid.UUID) *dto.Promotion {
	return &dto.Promotion{
		PromotionId:       p.PromotionId,
		Name:              p.Name,
		Description:       p.Description,
		DiscountType:      p.DiscountType,
		DiscountValue:     p.DiscountValue,
		TargetType:        p.TargetType,
		CouponCode:        p.CouponCode,
		MinOrderAmount:    p.MinOrderAmount,
		MaxDiscountAmount: p.MaxDiscountAmount,
		UsageLimit:        p.UsageLimit,
		PerUserLimit:      p.PerUserLimit,
		UsageCount:        p.UsageCount,
		StartDate:         p.StartDate,
		EndDate:           p.EndDate,
		IsActive:          p.IsActive,
		CreatedAt:         p.CreatedAt,
		UpdatedAt:         p.UpdatedAt,
		ProductIds:        uuidListToStrings(productIds),
		CategoryIds:       uuidListToStrings(categoryIds),
	}
}

func getPromotionResultToResponse(p *dto.GetPromotionByIdResult, productIds, categoryIds []uuid.UUID) *dto.Promotion {
	return &dto.Promotion{
		PromotionId:       p.PromotionId,
		Name:              p.Name,
		Description:       p.Description,
		DiscountType:      p.DiscountType,
		DiscountValue:     p.DiscountValue,
		TargetType:        p.TargetType,
		CouponCode:        p.CouponCode,
		MinOrderAmount:    p.MinOrderAmount,
		MaxDiscountAmount: p.MaxDiscountAmount,
		UsageLimit:        p.UsageLimit,
		PerUserLimit:      p.PerUserLimit,
		UsageCount:        p.UsageCount,
		StartDate:         p.StartDate,
		EndDate:           p.EndDate,
		IsActive:          p.IsActive,
		CreatedAt:         p.CreatedAt,
		UpdatedAt:         p.UpdatedAt,
		ProductIds:        uuidListToStrings(productIds),
		CategoryIds:       uuidListToStrings(categoryIds),
	}
}

func listPromotionResultToResponse(p *dto.ListPromotionsResult) *dto.Promotion {
	return &dto.Promotion{
		PromotionId:       p.PromotionId,
		Name:              p.Name,
		Description:       p.Description,
		DiscountType:      p.DiscountType,
		DiscountValue:     p.DiscountValue,
		TargetType:        p.TargetType,
		CouponCode:        p.CouponCode,
		MinOrderAmount:    p.MinOrderAmount,
		MaxDiscountAmount: p.MaxDiscountAmount,
		UsageLimit:        p.UsageLimit,
		PerUserLimit:      p.PerUserLimit,
		UsageCount:        p.UsageCount,
		StartDate:         p.StartDate,
		EndDate:           p.EndDate,
		IsActive:          p.IsActive,
		CreatedAt:         p.CreatedAt,
		UpdatedAt:         p.UpdatedAt,
	}
}

func activePromotionResultToResponse(p *dto.GetActivePromotionsResult) *dto.Promotion {
	return &dto.Promotion{
		PromotionId:       p.PromotionId,
		Name:              p.Name,
		Description:       p.Description,
		DiscountType:      p.DiscountType,
		DiscountValue:     p.DiscountValue,
		TargetType:        p.TargetType,
		CouponCode:        p.CouponCode,
		MinOrderAmount:    p.MinOrderAmount,
		MaxDiscountAmount: p.MaxDiscountAmount,
		UsageLimit:        p.UsageLimit,
		PerUserLimit:      p.PerUserLimit,
		UsageCount:        p.UsageCount,
		StartDate:         p.StartDate,
		EndDate:           p.EndDate,
		IsActive:          p.IsActive,
		CreatedAt:         p.CreatedAt,
		UpdatedAt:         p.UpdatedAt,
	}
}

func activePromotionByProductResultToResponse(p *dto.GetActivePromotionsByProductIdResult) *dto.Promotion {
	return &dto.Promotion{
		PromotionId:       p.PromotionId,
		Name:              p.Name,
		Description:       p.Description,
		DiscountType:      p.DiscountType,
		DiscountValue:     p.DiscountValue,
		TargetType:        p.TargetType,
		CouponCode:        p.CouponCode,
		MinOrderAmount:    p.MinOrderAmount,
		MaxDiscountAmount: p.MaxDiscountAmount,
		UsageLimit:        p.UsageLimit,
		PerUserLimit:      p.PerUserLimit,
		UsageCount:        p.UsageCount,
		StartDate:         p.StartDate,
		EndDate:           p.EndDate,
		IsActive:          p.IsActive,
		CreatedAt:         p.CreatedAt,
		UpdatedAt:         p.UpdatedAt,
	}
}

func couponPromotionToGetResult(p *dto.GetPromotionByCouponCodeResult) *dto.GetPromotionByIdResult {
	return &dto.GetPromotionByIdResult{
		PromotionId:       p.PromotionId,
		Name:              p.Name,
		Description:       p.Description,
		DiscountType:      p.DiscountType,
		DiscountValue:     p.DiscountValue,
		TargetType:        p.TargetType,
		CouponCode:        p.CouponCode,
		MinOrderAmount:    p.MinOrderAmount,
		MaxDiscountAmount: p.MaxDiscountAmount,
		UsageLimit:        p.UsageLimit,
		PerUserLimit:      p.PerUserLimit,
		UsageCount:        p.UsageCount,
		StartDate:         p.StartDate,
		EndDate:           p.EndDate,
		IsActive:          p.IsActive,
		CreatedAt:         p.CreatedAt,
		UpdatedAt:         p.UpdatedAt,
	}
}
