package v1

import (
	"context"
	"errors"
	"time"

	"github.com/Baocq711/be-dacn/product-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/product-service/internal/domains/flash_sale/v1/dto"
	"github.com/Baocq711/be-dacn/product-service/internal/domains/flash_sale/v1/enum"
	"github.com/Baocq711/be-dacn/product-service/internal/platform/db"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	sharedDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/utils/converter"
)

type ServiceDeps struct {
	FlashSaleRepository Repository
	Tx                  db.TxManager

	Grpc *grpc.Error
}

type Service interface {
	CreateFlashSale(context.Context, *dto.CreateFlashSaleInput) (*dto.CreateFlashSaleResponse, error)
	UpdateFlashSale(context.Context, *dto.UpdateFlashSaleInput) (*dto.UpdateFlashSaleResponse, error)
	GetFlashSaleById(context.Context, *dto.GetFlashSaleByIdInput) (*dto.GetFlashSaleByIdResponse, error)
	ListFlashSales(context.Context, *dto.ListFlashSalesInput) (*dto.ListFlashSalesResponse, error)
	DeleteFlashSale(context.Context, *dto.DeleteFlashSaleInput) error
	GetActiveFlashSales(context.Context) (*dto.GetActiveFlashSalesResponse, error)
	GetFlashSalePrices(context.Context, *dto.GetFlashSalePricesInput) (*dto.GetFlashSalePricesResponse, error)
	IncrementFlashSaleItemSoldCount(context.Context, *dto.IncrementFlashSaleItemSoldCountInput) error
}

type service struct {
	flashSaleRepository Repository
	tx                  db.TxManager
	grpc                *grpc.Error
}

func NewService(deps ServiceDeps) Service {
	return &service{
		flashSaleRepository: deps.FlashSaleRepository,
		tx:                  deps.Tx,
		grpc:                deps.Grpc,
	}
}

func (s *service) CreateFlashSale(ctx context.Context, input *dto.CreateFlashSaleInput) (*dto.CreateFlashSaleResponse, error) {
	startTime := input.StartTime
	endTime := input.EndTime

	status := enum.FlashSaleStatus_SCHEDULED
	now := time.Now()
	if now.After(startTime) && now.Before(endTime) {
		status = enum.FlashSaleStatus_ACTIVE
	} else if now.After(endTime) {
		status = enum.FlashSaleStatus_ENDED
	}

	var flashSale *dto.CreateFlashSaleResult
	var items []*dto.AddFlashSaleItemResult

	err := s.tx.ExecTx(ctx, func(q sqlc.Querier) error {
		txRepo := NewRepository(q)

		var txErr error
		flashSale, txErr = txRepo.CreateFlashSale(ctx, &dto.CreateFlashSaleParams{
			Name:        input.Name,
			Description: input.Description,
			StartTime:   startTime,
			EndTime:     endTime,
			Status:      status,
		})
		if txErr != nil {
			return txErr
		}

		items = make([]*dto.AddFlashSaleItemResult, len(input.Items))
		for i, item := range input.Items {
			itemResult, txErr := txRepo.AddFlashSaleItem(ctx, &dto.AddFlashSaleItemParams{
				FlashSaleId: flashSale.FlashSaleId,
				VariantId:   item.VariantId,
				FlashPrice:  item.FlashPrice,
				StockLimit:  item.StockLimit,
			})
			if txErr != nil {
				return txErr
			}
			items[i] = itemResult
		}

		return nil
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi tạo flash sale")
	}

	flashSaleItems := make([]*dto.FlashSaleItem, len(items))
	for i, item := range items {
		flashSaleItems[i] = &dto.FlashSaleItem{
			FlashSaleItemId: item.FlashSaleItemId,
			VariantId:       item.VariantId,
			FlashPrice:      item.FlashPrice,
			OriginalPrice:   item.OriginalPrice,
			StockLimit:      item.StockLimit,
			SoldCount:       item.SoldCount,
		}
	}

	return &dto.CreateFlashSaleResponse{FlashSale: &dto.FlashSale{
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
	}}, nil
}

func (s *service) UpdateFlashSale(ctx context.Context, input *dto.UpdateFlashSaleInput) (*dto.UpdateFlashSaleResponse, error) {
	_, err := s.flashSaleRepository.GetFlashSaleById(ctx, &dto.GetFlashSaleByIdParams{FlashSaleId: input.FlashSaleId})
	if err != nil {
		if errors.Is(err, ErrFlashSaleNotFound) {
			return nil, s.grpc.NotFound("Flash sale không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy flash sale để cập nhật")
	}

	var updateResult *dto.UpdateFlashSaleResult
	var startTime, endTime *time.Time
	if input.StartTime != nil {
		t := converter.StringToTime(*input.StartTime)
		startTime = &t
	}
	if input.EndTime != nil {
		t := converter.StringToTime(*input.EndTime)
		endTime = &t
	}

	err = s.tx.ExecTx(ctx, func(q sqlc.Querier) error {
		txRepo := NewRepository(q)

		var txErr error
		updateResult, txErr = txRepo.UpdateFlashSale(ctx, &dto.UpdateFlashSaleParams{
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
			if txErr = txRepo.RemoveFlashSaleItems(ctx, &dto.RemoveFlashSaleItemsParams{
				FlashSaleId: input.FlashSaleId,
			}); txErr != nil {
				return txErr
			}
			for _, item := range input.Items {
				if _, txErr = txRepo.AddFlashSaleItem(ctx, &dto.AddFlashSaleItemParams{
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
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi cập nhật flash sale")
	}

	itemResults, err := s.flashSaleRepository.ListFlashSaleItemsByFlashSaleId(ctx, &dto.ListFlashSaleItemsByFlashSaleIdParams{
		FlashSaleId: input.FlashSaleId,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy danh sách items của flash sale")
	}

	flashSaleItems := make([]*dto.UpdateFlashSaleItem, len(itemResults))
	for i, item := range itemResults {
		itemId := item.FlashSaleItemId.String()
		flashSaleItems[i] = &dto.UpdateFlashSaleItem{
			FlashSaleItemId: &itemId,
			VariantId:       item.VariantId,
			FlashPrice:      item.FlashPrice,
			StockLimit:      item.StockLimit,
		}
	}

	name := updateResult.Name
	isActive := updateResult.IsActive
	start := updateResult.StartTime
	end := updateResult.EndTime
	return &dto.UpdateFlashSaleResponse{
		FlashSaleId: updateResult.FlashSaleId,
		Name:        &name,
		Description: updateResult.Description,
		StartTime:   &start,
		EndTime:     &end,
		IsActive:    &isActive,
		Items:       flashSaleItems,
	}, nil
}

func (s *service) GetFlashSaleById(ctx context.Context, input *dto.GetFlashSaleByIdInput) (*dto.GetFlashSaleByIdResponse, error) {
	result, err := s.flashSaleRepository.GetFlashSaleById(ctx, &dto.GetFlashSaleByIdParams{FlashSaleId: input.FlashSaleId})
	if err != nil {
		if errors.Is(err, ErrFlashSaleNotFound) {
			return nil, s.grpc.NotFound("Flash sale không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy flash sale")
	}

	itemResults, err := s.flashSaleRepository.ListFlashSaleItemsByFlashSaleId(ctx, &dto.ListFlashSaleItemsByFlashSaleIdParams{
		FlashSaleId: input.FlashSaleId,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy danh sách items của flash sale")
	}

	flashSaleItems := make([]*dto.FlashSaleItem, len(itemResults))
	for i, item := range itemResults {
		flashSaleItems[i] = &dto.FlashSaleItem{
			FlashSaleItemId: item.FlashSaleItemId,
			VariantId:       item.VariantId,
			FlashPrice:      item.FlashPrice,
			OriginalPrice:   item.OriginalPrice,
			StockLimit:      item.StockLimit,
			SoldCount:       item.SoldCount,
		}
	}

	return &dto.GetFlashSaleByIdResponse{FlashSale: &dto.FlashSale{
		FlashSaleId: result.FlashSaleId,
		Name:        result.Name,
		Description: result.Description,
		StartTime:   result.StartTime,
		EndTime:     result.EndTime,
		Status:      result.Status,
		IsActive:    result.IsActive,
		CreatedAt:   result.CreatedAt,
		UpdatedAt:   result.UpdatedAt,
		Items:       flashSaleItems,
	}}, nil
}

func (s *service) ListFlashSales(ctx context.Context, input *dto.ListFlashSalesInput) (*dto.ListFlashSalesResponse, error) {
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

	type flashSalesResult struct {
		flashSales []*dto.ListFlashSalesResult
		err        error
	}
	type countResult struct {
		count int64
		err   error
	}
	flashSalesChan := make(chan flashSalesResult, 1)
	countChan := make(chan countResult, 1)
	go func() {
		flashSales, err := s.flashSaleRepository.ListFlashSales(ctx, &dto.ListFlashSalesParams{
			Status: input.Status,
			Offset: offset,
			Limit:  limit,
		})
		flashSalesChan <- flashSalesResult{flashSales: flashSales, err: err}
	}()
	go func() {
		count, err := s.flashSaleRepository.CountFlashSales(ctx, &dto.CountFlashSalesParams{
			Status: input.Status,
		})
		countChan <- countResult{count: count, err: err}
	}()
	fsResult := <-flashSalesChan
	cntResult := <-countChan
	if fsResult.err != nil {
		return nil, s.grpc.MapDBToGRPC(fsResult.err, "Lỗi khi lấy danh sách flash sale")
	}
	if cntResult.err != nil {
		return nil, s.grpc.MapDBToGRPC(cntResult.err, "Lỗi khi đếm flash sale")
	}

	flashSales := make([]*dto.FlashSale, len(fsResult.flashSales))
	for i, fs := range fsResult.flashSales {
		flashSales[i] = &dto.FlashSale{
			FlashSaleId: fs.FlashSaleId,
			Name:        fs.Name,
			Description: fs.Description,
			StartTime:   fs.StartTime,
			EndTime:     fs.EndTime,
			Status:      fs.Status,
			IsActive:    fs.IsActive,
			CreatedAt:   fs.CreatedAt,
			UpdatedAt:   fs.UpdatedAt,
		}
	}

	totalPages := (cntResult.count + limit - 1) / limit

	return &dto.ListFlashSalesResponse{
		FlashSales: flashSales,
		PaginationResponse: &sharedDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  cntResult.count,
			TotalPages:  totalPages,
		},
	}, nil
}

func (s *service) DeleteFlashSale(ctx context.Context, input *dto.DeleteFlashSaleInput) error {
	_, err := s.flashSaleRepository.GetFlashSaleById(ctx, &dto.GetFlashSaleByIdParams{FlashSaleId: input.FlashSaleId})
	if err != nil {
		if errors.Is(err, ErrFlashSaleNotFound) {
			return s.grpc.NotFound("Flash sale không tồn tại")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi khi lấy flash sale để xóa")
	}

	if err := s.flashSaleRepository.DeleteFlashSale(ctx, &dto.DeleteFlashSaleParams{FlashSaleId: input.FlashSaleId}); err != nil {
		return s.grpc.MapDBToGRPC(err, "Lỗi xóa flash sale")
	}

	return nil
}

func (s *service) GetActiveFlashSales(ctx context.Context) (*dto.GetActiveFlashSalesResponse, error) {
	results, err := s.flashSaleRepository.GetActiveFlashSales(ctx)
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy flash sale đang hoạt động")
	}

	flashSales := make([]*dto.FlashSale, len(results))
	for i, r := range results {
		// Fetch items for each active flash sale
		itemResults, err := s.flashSaleRepository.ListFlashSaleItemsByFlashSaleId(ctx, &dto.ListFlashSaleItemsByFlashSaleIdParams{
			FlashSaleId: r.FlashSaleId,
		})
		if err != nil {
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy items của flash sale")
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
			FlashSaleId: r.FlashSaleId,
			Name:        r.Name,
			Description: r.Description,
			StartTime:   r.StartTime,
			EndTime:     r.EndTime,
			Status:      r.Status,
			IsActive:    r.IsActive,
			CreatedAt:   r.CreatedAt,
			UpdatedAt:   r.UpdatedAt,
			Items:       items,
		}
	}

	return &dto.GetActiveFlashSalesResponse{FlashSales: flashSales}, nil
}

func (s *service) GetFlashSalePrices(ctx context.Context, input *dto.GetFlashSalePricesInput) (*dto.GetFlashSalePricesResponse, error) {
	results, err := s.flashSaleRepository.GetFlashSalePricesByVariantIds(ctx, input.VariantIds)
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy giá flash sale")
	}

	prices := make([]*dto.FlashSalePriceItem, len(results))
	for i, r := range results {
		prices[i] = &dto.FlashSalePriceItem{
			VariantId:     r.VariantId,
			FlashPrice:    r.FlashPrice,
			OriginalPrice: r.OriginalPrice,
			FlashSaleId:   r.FlashSaleId,
		}
	}

	return &dto.GetFlashSalePricesResponse{Prices: prices}, nil
}

func (s *service) IncrementFlashSaleItemSoldCount(ctx context.Context, input *dto.IncrementFlashSaleItemSoldCountInput) error {
	rowsAffected, err := s.flashSaleRepository.IncrementFlashSaleItemSoldCount(ctx, &dto.IncrementFlashSaleItemSoldCountParams{
		FlashSaleId: input.FlashSaleId,
		VariantId:   input.VariantId,
		Quantity:    input.Quantity,
	})
	if err != nil {
		return s.grpc.MapDBToGRPC(err, "Lỗi cập nhật số lượng đã bán")
	}

	if rowsAffected == 0 {
		return s.grpc.InvalidArgument("Sản phẩm flash sale đã hết hàng hoặc không tồn tại")
	}

	return nil
}
