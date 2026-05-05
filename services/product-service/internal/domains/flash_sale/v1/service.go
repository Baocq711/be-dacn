package v1

import (
	"context"
	"errors"
	"time"

	"github.com/Baocq711/be-dacn/product-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/product-service/internal/domains/flash_sale/v1/dto"
	flashSaleEnumV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/flash_sale/v1/enum"
	"github.com/Baocq711/be-dacn/product-service/internal/platform/db"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	"github.com/Baocq711/be-dacn/shared/pkg/utils/converter"
)

const (
	defaultPage  int64 = 1
	defaultLimit int64 = 10
)

type ServiceDeps struct {
	Repository       Repository
	RepositoryMapper dto.RepositoryMapper
	Tx               db.TxManager

	Grpc *grpc.Error
}

type Service interface {
	CreateFlashSale(context.Context, *dto.CreateFlashSaleInput, metadata.RequestMetadata) (*dto.CreateFlashSaleResponse, error)
	UpdateFlashSale(context.Context, *dto.UpdateFlashSaleInput, metadata.RequestMetadata) (*dto.UpdateFlashSaleResponse, error)
	GetFlashSaleById(context.Context, *dto.GetFlashSaleByIdInput, metadata.RequestMetadata) (*dto.GetFlashSaleByIdResponse, error)
	ListFlashSales(context.Context, *dto.ListFlashSalesInput, metadata.RequestMetadata) (*dto.ListFlashSalesResponse, error)
	DeleteFlashSale(context.Context, *dto.DeleteFlashSaleInput, metadata.RequestMetadata) error
	GetActiveFlashSales(context.Context, metadata.RequestMetadata) (*dto.GetActiveFlashSalesResponse, error)
	GetFlashSalePrices(context.Context, *dto.GetFlashSalePricesInput, metadata.RequestMetadata) (*dto.GetFlashSalePricesResponse, error)
	IncrementFlashSaleItemSoldCount(context.Context, *dto.IncrementFlashSaleItemSoldCountInput, metadata.RequestMetadata) error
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

func (s *service) CreateFlashSale(ctx context.Context, input *dto.CreateFlashSaleInput, md metadata.RequestMetadata) (*dto.CreateFlashSaleResponse, error) {
	if !input.EndTime.After(input.StartTime) {
		return nil, s.grpc.InvalidArgument("Thời gian kết thúc phải sau thời gian bắt đầu")
	}

	statusValue := flashSaleEnumV1.FlashSaleStatus_SCHEDULED
	now := time.Now()
	if !input.StartTime.After(now) && input.EndTime.After(now) {
		statusValue = flashSaleEnumV1.FlashSaleStatus_ACTIVE
	}
	if !input.EndTime.After(now) {
		statusValue = flashSaleEnumV1.FlashSaleStatus_ENDED
	}

	var flashSale *dto.CreateFlashSaleResult
	flashSaleItems := make([]*dto.FlashSaleItem, 0, len(input.Items))

	err := s.tx.ExecTx(ctx, func(q sqlc.Querier) error {
		repository := NewRepository(q, s.repositoryMapper)

		var txErr error
		flashSale, txErr = repository.CreateFlashSale(ctx, &dto.CreateFlashSaleParams{
			Name:        input.Name,
			Description: input.Description,
			StartTime:   input.StartTime,
			EndTime:     input.EndTime,
			Status:      statusValue,
		})
		if txErr != nil {
			return txErr
		}

		for _, item := range input.Items {
			itemResult, txErr := repository.AddFlashSaleItem(ctx, &dto.AddFlashSaleItemParams{
				FlashSaleId: flashSale.FlashSaleId,
				VariantId:   item.VariantId,
				FlashPrice:  item.FlashPrice,
				StockLimit:  item.StockLimit,
			})
			if txErr != nil {
				return txErr
			}

			flashSaleItems = append(flashSaleItems, &dto.FlashSaleItem{
				FlashSaleItemId: itemResult.FlashSaleItemId,
				VariantId:       itemResult.VariantId,
				FlashPrice:      itemResult.FlashPrice,
				OriginalPrice:   itemResult.OriginalPrice,
				StockLimit:      itemResult.StockLimit,
				SoldCount:       itemResult.SoldCount,
			})
		}

		return nil
	})
	if err != nil {
		if errors.Is(err, ErrFlashSaleNotFound) {
			return nil, s.grpc.NotFound("Flash sale không tồn tại")
		}
		if errors.Is(err, ErrStockLimitReached) {
			return nil, s.grpc.FailedPrecondition("Sản phẩm flash sale đã hết hàng")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi tạo flash sale")
	}

	return &dto.CreateFlashSaleResponse{
		FlashSale: &dto.FlashSale{
			FlashSaleId: flashSale.FlashSaleId,
			Name:        flashSale.Name,
			Description: flashSale.Description,
			StartTime:   flashSale.StartTime,
			EndTime:     flashSale.EndTime,
			Status:      flashSale.Status,
			IsActive:    flashSale.IsActive,
			CreatedAt:   flashSale.CreatedAt,
			UpdatedAt:   flashSale.UpdatedAt,
			Items:       flashSaleItems,
		},
	}, nil
}

func (s *service) UpdateFlashSale(ctx context.Context, input *dto.UpdateFlashSaleInput, md metadata.RequestMetadata) (*dto.UpdateFlashSaleResponse, error) {
	if input.Name == nil && input.Description == nil && input.StartTime == nil && input.EndTime == nil && input.IsActive == nil && input.Items == nil {
		return nil, s.grpc.InvalidArgument("Cần cung cấp ít nhất một trường để cập nhật flash sale")
	}

	_, err := s.repository.GetFlashSaleById(ctx, &dto.GetFlashSaleByIdParams{
		FlashSaleId: input.FlashSaleId,
	})
	if err != nil {
		if errors.Is(err, ErrFlashSaleNotFound) {
			return nil, s.grpc.NotFound("Flash sale không tồn tại")
		}
		if errors.Is(err, ErrStockLimitReached) {
			return nil, s.grpc.FailedPrecondition("Sản phẩm flash sale đã hết hàng")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy flash sale để cập nhật")
	}

	var startTime *time.Time
	var endTime *time.Time

	if input.StartTime != nil {
		value := converter.StringToTime(*input.StartTime)
		startTime = &value
	}
	if input.EndTime != nil {
		value := converter.StringToTime(*input.EndTime)
		endTime = &value
	}
	if startTime != nil && endTime != nil && !endTime.After(*startTime) {
		return nil, s.grpc.InvalidArgument("Thời gian kết thúc phải sau thời gian bắt đầu")
	}

	var result *dto.UpdateFlashSaleResult

	err = s.tx.ExecTx(ctx, func(q sqlc.Querier) error {
		repository := NewRepository(q, s.repositoryMapper)

		var txErr error
		result, txErr = repository.UpdateFlashSale(ctx, &dto.UpdateFlashSaleParams{
			FlashSaleId: input.FlashSaleId,
			Name:        input.Name,
			Description: input.Description,
			StartTime:   startTime,
			EndTime:     endTime,
			IsActive:    input.IsActive,
		})
		if txErr != nil {
			return txErr
		}

		if input.Items != nil {
			if txErr = repository.RemoveFlashSaleItems(ctx, &dto.RemoveFlashSaleItemsParams{
				FlashSaleId: input.FlashSaleId,
			}); txErr != nil {
				return txErr
			}

			for _, item := range input.Items {
				if _, txErr = repository.AddFlashSaleItem(ctx, &dto.AddFlashSaleItemParams{
					FlashSaleId: input.FlashSaleId,
					VariantId:   item.VariantId,
					FlashPrice:  item.FlashPrice,
					StockLimit:  item.StockLimit,
				}); txErr != nil {
					return txErr
				}
			}
		}

		return nil
	})
	if err != nil {
		if errors.Is(err, ErrFlashSaleNotFound) {
			return nil, s.grpc.NotFound("Flash sale không tồn tại")
		}
		if errors.Is(err, ErrStockLimitReached) {
			return nil, s.grpc.FailedPrecondition("Sản phẩm flash sale đã hết hàng")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi cập nhật flash sale")
	}

	itemResults, err := s.repository.ListFlashSaleItemsByFlashSaleId(ctx, &dto.ListFlashSaleItemsByFlashSaleIdParams{
		FlashSaleId: input.FlashSaleId,
	})
	if err != nil {
		if errors.Is(err, ErrFlashSaleNotFound) {
			return nil, s.grpc.NotFound("Flash sale không tồn tại")
		}
		if errors.Is(err, ErrStockLimitReached) {
			return nil, s.grpc.FailedPrecondition("Sản phẩm flash sale đã hết hàng")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy danh sách items của flash sale")
	}

	items := make([]*dto.FlashSaleItem, len(itemResults))
	for i, item := range itemResults {
		items[i] = &dto.FlashSaleItem{
			FlashSaleItemId: item.FlashSaleItemId,
			VariantId:       item.VariantId,
			FlashPrice:      item.FlashPrice,
			OriginalPrice:   item.OriginalPrice,
			StockLimit:      item.StockLimit,
			SoldCount:       item.SoldCount,
		}
	}

	return &dto.UpdateFlashSaleResponse{
		FlashSale: &dto.FlashSale{
			FlashSaleId: result.FlashSaleId,
			Name:        result.Name,
			Description: result.Description,
			StartTime:   result.StartTime,
			EndTime:     result.EndTime,
			Status:      result.Status,
			IsActive:    result.IsActive,
			CreatedAt:   result.CreatedAt,
			UpdatedAt:   result.UpdatedAt,
			Items:       items,
		},
	}, nil
}

func (s *service) GetFlashSaleById(ctx context.Context, input *dto.GetFlashSaleByIdInput, md metadata.RequestMetadata) (*dto.GetFlashSaleByIdResponse, error) {
	result, err := s.repository.GetFlashSaleById(ctx, &dto.GetFlashSaleByIdParams{
		FlashSaleId: input.FlashSaleId,
	})
	if err != nil {
		if errors.Is(err, ErrFlashSaleNotFound) {
			return nil, s.grpc.NotFound("Flash sale không tồn tại")
		}
		if errors.Is(err, ErrStockLimitReached) {
			return nil, s.grpc.FailedPrecondition("Sản phẩm flash sale đã hết hàng")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy flash sale")
	}

	itemResults, err := s.repository.ListFlashSaleItemsByFlashSaleId(ctx, &dto.ListFlashSaleItemsByFlashSaleIdParams{
		FlashSaleId: input.FlashSaleId,
	})
	if err != nil {
		if errors.Is(err, ErrFlashSaleNotFound) {
			return nil, s.grpc.NotFound("Flash sale không tồn tại")
		}
		if errors.Is(err, ErrStockLimitReached) {
			return nil, s.grpc.FailedPrecondition("Sản phẩm flash sale đã hết hàng")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy danh sách items của flash sale")
	}

	items := make([]*dto.FlashSaleItem, len(itemResults))
	for i, item := range itemResults {
		items[i] = &dto.FlashSaleItem{
			FlashSaleItemId: item.FlashSaleItemId,
			VariantId:       item.VariantId,
			FlashPrice:      item.FlashPrice,
			OriginalPrice:   item.OriginalPrice,
			StockLimit:      item.StockLimit,
			SoldCount:       item.SoldCount,
		}
	}

	return &dto.GetFlashSaleByIdResponse{
		FlashSale: &dto.FlashSale{
			FlashSaleId: result.FlashSaleId,
			Name:        result.Name,
			Description: result.Description,
			StartTime:   result.StartTime,
			EndTime:     result.EndTime,
			Status:      result.Status,
			IsActive:    result.IsActive,
			CreatedAt:   result.CreatedAt,
			UpdatedAt:   result.UpdatedAt,
			Items:       items,
		},
	}, nil
}

func (s *service) ListFlashSales(ctx context.Context, input *dto.ListFlashSalesInput, md metadata.RequestMetadata) (*dto.ListFlashSalesResponse, error) {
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

	results, err := s.repository.ListFlashSales(ctx, &dto.ListFlashSalesParams{
		Status: input.Status,
		Offset: offset,
		Limit:  limit,
	})
	if err != nil {
		if errors.Is(err, ErrFlashSaleNotFound) {
			return nil, s.grpc.NotFound("Flash sale không tồn tại")
		}
		if errors.Is(err, ErrStockLimitReached) {
			return nil, s.grpc.FailedPrecondition("Sản phẩm flash sale đã hết hàng")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy danh sách flash sale")
	}

	totalItems, err := s.repository.CountFlashSales(ctx, &dto.CountFlashSalesParams{
		Status: input.Status,
	})
	if err != nil {
		if errors.Is(err, ErrFlashSaleNotFound) {
			return nil, s.grpc.NotFound("Flash sale không tồn tại")
		}
		if errors.Is(err, ErrStockLimitReached) {
			return nil, s.grpc.FailedPrecondition("Sản phẩm flash sale đã hết hàng")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi đếm flash sale")
	}

	flashSales := make([]*dto.FlashSale, len(results))
	for i, result := range results {
		itemResults, err := s.repository.ListFlashSaleItemsByFlashSaleId(ctx, &dto.ListFlashSaleItemsByFlashSaleIdParams{
			FlashSaleId: result.FlashSaleId,
		})
		if err != nil {
			if errors.Is(err, ErrFlashSaleNotFound) {
				return nil, s.grpc.NotFound("Flash sale không tồn tại")
			}
			if errors.Is(err, ErrStockLimitReached) {
				return nil, s.grpc.FailedPrecondition("Sản phẩm flash sale đã hết hàng")
			}
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy danh sách items của flash sale")
		}

		items := make([]*dto.FlashSaleItem, len(itemResults))
		for j, item := range itemResults {
			items[j] = &dto.FlashSaleItem{
				FlashSaleItemId: item.FlashSaleItemId,
				VariantId:       item.VariantId,
				FlashPrice:      item.FlashPrice,
				OriginalPrice:   item.OriginalPrice,
				StockLimit:      item.StockLimit,
				SoldCount:       item.SoldCount,
			}
		}

		flashSales[i] = &dto.FlashSale{
			FlashSaleId: result.FlashSaleId,
			Name:        result.Name,
			Description: result.Description,
			StartTime:   result.StartTime,
			EndTime:     result.EndTime,
			Status:      result.Status,
			IsActive:    result.IsActive,
			CreatedAt:   result.CreatedAt,
			UpdatedAt:   result.UpdatedAt,
			Items:       items,
		}
	}

	return &dto.ListFlashSalesResponse{
		FlashSales: flashSales,
		PaginationResponse: &grpcDto.PaginationResponse{
			TotalItems:  totalItems,
			CurrentPage: page,
			PageSize:    limit,
			TotalPages:  (totalItems + limit - 1) / limit,
		},
	}, nil
}

func (s *service) DeleteFlashSale(ctx context.Context, input *dto.DeleteFlashSaleInput, md metadata.RequestMetadata) error {
	err := s.repository.DeleteFlashSale(ctx, &dto.DeleteFlashSaleParams{
		FlashSaleId: input.FlashSaleId,
	})
	if err != nil {
		if errors.Is(err, ErrFlashSaleNotFound) {
			return s.grpc.NotFound("Flash sale không tồn tại")
		}
		if errors.Is(err, ErrStockLimitReached) {
			return s.grpc.FailedPrecondition("Sản phẩm flash sale đã hết hàng")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi xoá flash sale")
	}

	return nil
}

func (s *service) GetActiveFlashSales(ctx context.Context, md metadata.RequestMetadata) (*dto.GetActiveFlashSalesResponse, error) {
	results, err := s.repository.GetActiveFlashSales(ctx)
	if err != nil {
		if errors.Is(err, ErrFlashSaleNotFound) {
			return nil, s.grpc.NotFound("Flash sale không tồn tại")
		}
		if errors.Is(err, ErrStockLimitReached) {
			return nil, s.grpc.FailedPrecondition("Sản phẩm flash sale đã hết hàng")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy danh sách flash sale đang hoạt động")
	}

	flashSales := make([]*dto.FlashSale, len(results))
	for i, result := range results {
		itemResults, err := s.repository.ListFlashSaleItemsByFlashSaleId(ctx, &dto.ListFlashSaleItemsByFlashSaleIdParams{
			FlashSaleId: result.FlashSaleId,
		})
		if err != nil {
			if errors.Is(err, ErrFlashSaleNotFound) {
				return nil, s.grpc.NotFound("Flash sale không tồn tại")
			}
			if errors.Is(err, ErrStockLimitReached) {
				return nil, s.grpc.FailedPrecondition("Sản phẩm flash sale đã hết hàng")
			}
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy danh sách items của flash sale")
		}

		items := make([]*dto.FlashSaleItem, len(itemResults))
		for j, item := range itemResults {
			items[j] = &dto.FlashSaleItem{
				FlashSaleItemId: item.FlashSaleItemId,
				VariantId:       item.VariantId,
				FlashPrice:      item.FlashPrice,
				OriginalPrice:   item.OriginalPrice,
				StockLimit:      item.StockLimit,
				SoldCount:       item.SoldCount,
			}
		}

		flashSales[i] = &dto.FlashSale{
			FlashSaleId: result.FlashSaleId,
			Name:        result.Name,
			Description: result.Description,
			StartTime:   result.StartTime,
			EndTime:     result.EndTime,
			Status:      result.Status,
			IsActive:    result.IsActive,
			CreatedAt:   result.CreatedAt,
			UpdatedAt:   result.UpdatedAt,
			Items:       items,
		}
	}

	return &dto.GetActiveFlashSalesResponse{
		FlashSales: flashSales,
	}, nil
}

func (s *service) GetFlashSalePrices(ctx context.Context, input *dto.GetFlashSalePricesInput, md metadata.RequestMetadata) (*dto.GetFlashSalePricesResponse, error) {
	results, err := s.repository.GetFlashSalePricesByVariantIds(ctx, input.VariantIds)
	if err != nil {
		if errors.Is(err, ErrFlashSaleNotFound) {
			return nil, s.grpc.NotFound("Flash sale không tồn tại")
		}
		if errors.Is(err, ErrStockLimitReached) {
			return nil, s.grpc.FailedPrecondition("Sản phẩm flash sale đã hết hàng")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy giá flash sale")
	}

	prices := make([]*dto.FlashSalePriceItem, len(results))
	for i, result := range results {
		prices[i] = &dto.FlashSalePriceItem{
			VariantId:     result.VariantId,
			FlashPrice:    result.FlashPrice,
			OriginalPrice: result.OriginalPrice,
			FlashSaleId:   result.FlashSaleId,
		}
	}

	return &dto.GetFlashSalePricesResponse{
		Prices: prices,
	}, nil
}

func (s *service) IncrementFlashSaleItemSoldCount(ctx context.Context, input *dto.IncrementFlashSaleItemSoldCountInput, md metadata.RequestMetadata) error {
	rowsAffected, err := s.repository.IncrementFlashSaleItemSoldCount(ctx, &dto.IncrementFlashSaleItemSoldCountParams{
		FlashSaleId: input.FlashSaleId,
		VariantId:   input.VariantId,
		Quantity:    input.Quantity,
	})
	if err != nil {
		if errors.Is(err, ErrFlashSaleNotFound) {
			return s.grpc.NotFound("Flash sale không tồn tại")
		}
		if errors.Is(err, ErrStockLimitReached) {
			return s.grpc.FailedPrecondition("Sản phẩm flash sale đã hết hàng")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi cập nhật số lượng đã bán")
	}

	if rowsAffected == 0 {
		return s.grpc.InvalidArgument("Sản phẩm flash sale đã hết hàng hoặc không tồn tại")
	}

	return nil
}
