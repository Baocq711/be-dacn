package v1

import (
	"context"
	"errors"
	"fmt"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/inventory/v1/dto"
	"github.com/Baocq711/be-dacn/product-service/internal/domains/inventory/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	sharedDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type ServiceDeps struct {
	InventoryRepository Repository
	Grpc                *grpc.Error
}

type Service interface {
	CheckStock(context.Context, *dto.CheckStockInput) (*dto.CheckStockResponse, error)
	ReserveStock(context.Context, *dto.ReserveStockInput) error
	ReleaseStock(context.Context, *dto.ReleaseStockInput) error
	DeductStock(context.Context, *dto.DeductStockInput) error
	ReturnStock(context.Context, *dto.ReturnStockInput) error
	GetStockInfo(context.Context, *dto.GetStockInfoInput) (*dto.GetStockInfoResponse, error)
	UpdateStock(context.Context, *dto.UpdateStockInput) (*dto.UpdateStockResponse, error)
	SetLowStockThreshold(context.Context, *dto.SetLowStockThresholdInput) (*dto.SetLowStockThresholdResponse, error)
	SetAllowPreOrder(context.Context, *dto.SetAllowPreOrderInput) (*dto.SetAllowPreOrderResponse, error)
	ListLowStockVariants(context.Context, *dto.ListLowStockVariantsInput) (*dto.ListLowStockVariantsResponse, error)
	GetStockMovements(context.Context, *dto.GetStockMovementsInput) (*dto.GetStockMovementsResponse, error)
}

type service struct {
	inventoryRepository Repository
	grpc                *grpc.Error
}

func NewService(deps ServiceDeps) Service {
	return &service{
		inventoryRepository: deps.InventoryRepository,
		grpc:                deps.Grpc,
	}
}

func (s *service) CheckStock(ctx context.Context, input *dto.CheckStockInput) (*dto.CheckStockResponse, error) {
	allAvailable := true
	items := make([]*dto.CheckStockResultItem, len(input.Items))

	for i, item := range input.Items {
		info, err := s.inventoryRepository.GetVariantStockInfo(ctx, &dto.GetVariantStockInfoParams{VariantId: item.VariantId})
		if err != nil {
			if errors.Is(err, ErrVariantNotFound) {
				items[i] = &dto.CheckStockResultItem{
					VariantId: item.VariantId,
					Available: false,
				}
				allAvailable = false
				continue
			}
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra tồn kho")
		}

		available := info.AllowPreOrder || (info.Stock-info.ReservedStock) >= item.Quantity
		if !available {
			allAvailable = false
		}

		items[i] = &dto.CheckStockResultItem{
			VariantId:     info.VariantId,
			Available:     available,
			Stock:         info.Stock,
			ReservedStock: info.ReservedStock,
			AllowPreOrder: info.AllowPreOrder,
		}
	}

	return &dto.CheckStockResponse{AllAvailable: allAvailable, Items: items}, nil
}

func (s *service) ReserveStock(ctx context.Context, input *dto.ReserveStockInput) error {
	for _, item := range input.Items {
		infoBefore, err := s.inventoryRepository.GetVariantStockInfo(ctx, &dto.GetVariantStockInfoParams{VariantId: item.VariantId})
		if err != nil {
			return s.grpc.MapDBToGRPC(err, fmt.Sprintf("Lỗi lấy thông tin tồn kho biến thể %s", item.VariantId))
		}

		result, err := s.inventoryRepository.ReserveStock(ctx, &dto.ReserveStockParams{
			Delta:     item.Quantity,
			VariantId: item.VariantId,
		})
		if err != nil {
			if errors.Is(err, ErrReserveStockFailed) {
				return s.grpc.FailedPrecondition(fmt.Sprintf("Không đủ tồn kho cho biến thể %s", item.VariantId))
			}
			return s.grpc.MapDBToGRPC(err, "Lỗi đặt trước tồn kho")
		}

		s.recordMovement(ctx, item.VariantId, enum.StockMovementType_RESERVE, item.Quantity, infoBefore.Stock, result.Stock, infoBefore.ReservedStock, result.ReservedStock, &input.OrderId, nil)
	}

	return nil
}

func (s *service) ReleaseStock(ctx context.Context, input *dto.ReleaseStockInput) error {
	for _, item := range input.Items {
		infoBefore, err := s.inventoryRepository.GetVariantStockInfo(ctx, &dto.GetVariantStockInfoParams{VariantId: item.VariantId})
		if err != nil {
			return s.grpc.MapDBToGRPC(err, fmt.Sprintf("Lỗi lấy thông tin tồn kho biến thể %s", item.VariantId))
		}

		result, err := s.inventoryRepository.ReleaseStock(ctx, &dto.ReleaseStockParams{
			Delta:     item.Quantity,
			VariantId: item.VariantId,
		})
		if err != nil {
			if errors.Is(err, ErrReleaseStockFailed) {
				return s.grpc.FailedPrecondition(fmt.Sprintf("Không thể giải phóng tồn kho cho biến thể %s", item.VariantId))
			}
			return s.grpc.MapDBToGRPC(err, "Lỗi giải phóng tồn kho")
		}

		s.recordMovement(ctx, item.VariantId, enum.StockMovementType_RELEASE, -item.Quantity, infoBefore.Stock, result.Stock, infoBefore.ReservedStock, result.ReservedStock, &input.OrderId, nil)
	}

	return nil
}

func (s *service) DeductStock(ctx context.Context, input *dto.DeductStockInput) error {
	for _, item := range input.Items {
		infoBefore, err := s.inventoryRepository.GetVariantStockInfo(ctx, &dto.GetVariantStockInfoParams{VariantId: item.VariantId})
		if err != nil {
			return s.grpc.MapDBToGRPC(err, fmt.Sprintf("Lỗi lấy thông tin tồn kho biến thể %s", item.VariantId))
		}

		result, err := s.inventoryRepository.DeductStock(ctx, &dto.DeductStockParams{
			Delta:     item.Quantity,
			VariantId: item.VariantId,
		})
		if err != nil {
			if errors.Is(err, ErrDeductStockFailed) {
				return s.grpc.FailedPrecondition(fmt.Sprintf("Không thể trừ tồn kho cho biến thể %s", item.VariantId))
			}
			return s.grpc.MapDBToGRPC(err, "Lỗi trừ tồn kho")
		}

		s.recordMovement(ctx, item.VariantId, enum.StockMovementType_DEDUCT, -item.Quantity, infoBefore.Stock, result.Stock, infoBefore.ReservedStock, result.ReservedStock, &input.OrderId, nil)
	}

	return nil
}

func (s *service) ReturnStock(ctx context.Context, input *dto.ReturnStockInput) error {
	for _, item := range input.Items {
		infoBefore, err := s.inventoryRepository.GetVariantStockInfo(ctx, &dto.GetVariantStockInfoParams{VariantId: item.VariantId})
		if err != nil {
			return s.grpc.MapDBToGRPC(err, fmt.Sprintf("Lỗi lấy thông tin tồn kho biến thể %s", item.VariantId))
		}

		result, err := s.inventoryRepository.ReturnStock(ctx, &dto.ReturnStockParams{
			Delta:     item.Quantity,
			VariantId: item.VariantId,
		})
		if err != nil {
			if errors.Is(err, ErrReturnStockFailed) {
				return s.grpc.FailedPrecondition(fmt.Sprintf("Không thể hoàn tồn kho cho biến thể %s", item.VariantId))
			}
			return s.grpc.MapDBToGRPC(err, "Lỗi hoàn tồn kho")
		}

		s.recordMovement(ctx, item.VariantId, enum.StockMovementType_RETURN, item.Quantity, infoBefore.Stock, result.Stock, infoBefore.ReservedStock, result.ReservedStock, &input.OrderId, input.Note)
	}

	return nil
}

func (s *service) GetStockInfo(ctx context.Context, input *dto.GetStockInfoInput) (*dto.GetStockInfoResponse, error) {
	result, err := s.inventoryRepository.GetVariantStockInfo(ctx, &dto.GetVariantStockInfoParams{VariantId: input.VariantId})
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return nil, s.grpc.NotFound("Biến thể không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy thông tin tồn kho")
	}

	return &dto.GetStockInfoResponse{StockInfo: toStockInfo(result)}, nil
}

func (s *service) UpdateStock(ctx context.Context, input *dto.UpdateStockInput) (*dto.UpdateStockResponse, error) {
	infoBefore, err := s.inventoryRepository.GetVariantStockInfo(ctx, &dto.GetVariantStockInfoParams{VariantId: input.VariantId})
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return nil, s.grpc.NotFound("Biến thể không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy thông tin tồn kho")
	}

	result, err := s.inventoryRepository.UpdateVariantStock(ctx, &dto.UpdateVariantStockParams{
		Stock:     input.Stock,
		VariantId: input.VariantId,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi cập nhật tồn kho")
	}

	delta := input.Stock - infoBefore.Stock
	s.recordMovement(ctx, input.VariantId, enum.StockMovementType_ADJUSTMENT, delta, infoBefore.Stock, result.Stock, infoBefore.ReservedStock, result.ReservedStock, nil, input.Note)

	return &dto.UpdateStockResponse{StockInfo: &dto.StockInfo{
		VariantId:         result.VariantId,
		Stock:             result.Stock,
		ReservedStock:     result.ReservedStock,
		LowStockThreshold: result.LowStockThreshold,
		AllowPreOrder:     result.AllowPreOrder,
		IsLowStock:        (result.Stock - result.ReservedStock) <= result.LowStockThreshold,
	}}, nil
}

func (s *service) SetLowStockThreshold(ctx context.Context, input *dto.SetLowStockThresholdInput) (*dto.SetLowStockThresholdResponse, error) {
	result, err := s.inventoryRepository.SetLowStockThreshold(ctx, &dto.SetLowStockThresholdParams{
		Threshold: input.Threshold,
		VariantId: input.VariantId,
	})
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return nil, s.grpc.NotFound("Biến thể không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi cập nhật ngưỡng tồn kho thấp")
	}

	return &dto.SetLowStockThresholdResponse{StockInfo: &dto.StockInfo{
		VariantId:         result.VariantId,
		Stock:             result.Stock,
		ReservedStock:     result.ReservedStock,
		LowStockThreshold: result.LowStockThreshold,
		AllowPreOrder:     result.AllowPreOrder,
		IsLowStock:        (result.Stock - result.ReservedStock) <= result.LowStockThreshold,
	}}, nil
}

func (s *service) SetAllowPreOrder(ctx context.Context, input *dto.SetAllowPreOrderInput) (*dto.SetAllowPreOrderResponse, error) {
	result, err := s.inventoryRepository.SetAllowPreOrder(ctx, &dto.SetAllowPreOrderParams{
		Allow:     input.AllowPreOrder,
		VariantId: input.VariantId,
	})
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return nil, s.grpc.NotFound("Biến thể không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi cập nhật cho phép đặt trước")
	}

	return &dto.SetAllowPreOrderResponse{StockInfo: &dto.StockInfo{
		VariantId:         result.VariantId,
		Stock:             result.Stock,
		ReservedStock:     result.ReservedStock,
		LowStockThreshold: result.LowStockThreshold,
		AllowPreOrder:     result.AllowPreOrder,
		IsLowStock:        (result.Stock - result.ReservedStock) <= result.LowStockThreshold,
	}}, nil
}

func (s *service) ListLowStockVariants(ctx context.Context, input *dto.ListLowStockVariantsInput) (*dto.ListLowStockVariantsResponse, error) {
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

	type listResult struct {
		items []*dto.ListLowStockVariantsResult
		err   error
	}
	type countResult struct {
		count int64
		err   error
	}

	listChan := make(chan listResult, 1)
	countChan := make(chan countResult, 1)

	go func() {
		items, err := s.inventoryRepository.ListLowStockVariants(ctx, &dto.ListLowStockVariantsParams{
			Offset: offset,
			Limit:  limit,
		})
		listChan <- listResult{items: items, err: err}
	}()

	go func() {
		count, err := s.inventoryRepository.CountLowStockVariants(ctx)
		countChan <- countResult{count: count, err: err}
	}()

	lResult := <-listChan
	cResult := <-countChan

	if lResult.err != nil {
		return nil, s.grpc.MapDBToGRPC(lResult.err, "Lỗi lấy danh sách biến thể tồn kho thấp")
	}
	if cResult.err != nil {
		return nil, s.grpc.MapDBToGRPC(cResult.err, "Lỗi đếm biến thể tồn kho thấp")
	}

	items := make([]*dto.StockInfo, len(lResult.items))
	for i, v := range lResult.items {
		items[i] = &dto.StockInfo{
			VariantId:         v.VariantId,
			Stock:             v.Stock,
			ReservedStock:     v.ReservedStock,
			LowStockThreshold: v.LowStockThreshold,
			AllowPreOrder:     v.AllowPreOrder,
			IsLowStock:        true,
		}
	}

	totalPages := (cResult.count + limit - 1) / limit

	return &dto.ListLowStockVariantsResponse{
		Items: items,
		PaginationResponse: &sharedDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  cResult.count,
			TotalPages:  totalPages,
		},
	}, nil
}

func (s *service) GetStockMovements(ctx context.Context, input *dto.GetStockMovementsInput) (*dto.GetStockMovementsResponse, error) {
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

	type listResult struct {
		items []*dto.ListStockMovementsByVariantIdResult
		err   error
	}
	type countResult struct {
		count int64
		err   error
	}

	listChan := make(chan listResult, 1)
	countChan := make(chan countResult, 1)

	go func() {
		items, err := s.inventoryRepository.ListStockMovementsByVariantId(ctx, &dto.ListStockMovementsByVariantIdParams{
			VariantId: input.VariantId,
			Offset:    offset,
			Limit:     limit,
		})
		listChan <- listResult{items: items, err: err}
	}()

	go func() {
		count, err := s.inventoryRepository.CountStockMovementsByVariantId(ctx, &dto.CountStockMovementsByVariantIdParams{
			VariantId: input.VariantId,
		})
		countChan <- countResult{count: count, err: err}
	}()

	lResult := <-listChan
	cResult := <-countChan

	if lResult.err != nil {
		return nil, s.grpc.MapDBToGRPC(lResult.err, "Lỗi lấy lịch sử biến động tồn kho")
	}
	if cResult.err != nil {
		return nil, s.grpc.MapDBToGRPC(cResult.err, "Lỗi đếm lịch sử biến động tồn kho")
	}

	movements := make([]*dto.StockMovement, len(lResult.items))
	for i, v := range lResult.items {
		movements[i] = &dto.StockMovement{
			MovementId:  v.MovementId,
			VariantId:   v.VariantId,
			Type:        v.Type,
			Delta:       v.Delta,
			StockBefore: v.StockBefore,
			StockAfter:  v.StockAfter,
			ReservedStockBefore: v.ReservedStockBefore,
			ReservedStockAfter:  v.ReservedStockAfter,
			OrderId:     v.OrderId,
			Note:        v.Note,
			CreatedAt:   v.CreatedAt,
		}
	}

	totalPages := (cResult.count + limit - 1) / limit

	return &dto.GetStockMovementsResponse{
		Movements: movements,
		PaginationResponse: &sharedDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  cResult.count,
			TotalPages:  totalPages,
		},
	}, nil
}

func toStockInfo(result *dto.GetVariantStockInfoResult) *dto.StockInfo {
	return &dto.StockInfo{
		VariantId:         result.VariantId,
		Stock:             result.Stock,
		ReservedStock:     result.ReservedStock,
		LowStockThreshold: result.LowStockThreshold,
		AllowPreOrder:     result.AllowPreOrder,
		IsLowStock:        (result.Stock - result.ReservedStock) <= result.LowStockThreshold,
	}
}

func (s *service) recordMovement(ctx context.Context, variantId uuid.UUID, movementType enum.StockMovementType, delta, stockBefore, stockAfter, reservedStockBefore, reservedStockAfter int64, orderId *uuid.UUID, note *string) {
	_, _ = s.inventoryRepository.InsertStockMovement(ctx, &dto.InsertStockMovementParams{
		VariantId:           variantId,
		Type:                movementType,
		Delta:               delta,
		StockBefore:         stockBefore,
		StockAfter:          stockAfter,
		ReservedStockBefore: reservedStockBefore,
		ReservedStockAfter:  reservedStockAfter,
		OrderId:             orderId,
		Note:                note,
	})
}
