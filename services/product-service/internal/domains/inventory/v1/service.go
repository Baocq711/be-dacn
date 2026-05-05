package v1

import (
	"context"
	"errors"
	"fmt"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/inventory/v1/dto"
	inventoryEnumV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/inventory/v1/enum"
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
	CheckStock(context.Context, *dto.CheckStockInput, metadata.RequestMetadata) (*dto.CheckStockResponse, error)
	ReserveStock(context.Context, *dto.ReserveStockInput, metadata.RequestMetadata) error
	ReleaseStock(context.Context, *dto.ReleaseStockInput, metadata.RequestMetadata) error
	DeductStock(context.Context, *dto.DeductStockInput, metadata.RequestMetadata) error
	ReturnStock(context.Context, *dto.ReturnStockInput, metadata.RequestMetadata) error
	GetStockInfo(context.Context, *dto.GetStockInfoInput, metadata.RequestMetadata) (*dto.GetStockInfoResponse, error)
	UpdateStock(context.Context, *dto.UpdateStockInput, metadata.RequestMetadata) (*dto.UpdateStockResponse, error)
	SetLowStockThreshold(context.Context, *dto.SetLowStockThresholdInput, metadata.RequestMetadata) (*dto.SetLowStockThresholdResponse, error)
	SetAllowPreOrder(context.Context, *dto.SetAllowPreOrderInput, metadata.RequestMetadata) (*dto.SetAllowPreOrderResponse, error)
	ListLowStockVariants(context.Context, *dto.ListLowStockVariantsInput, metadata.RequestMetadata) (*dto.ListLowStockVariantsResponse, error)
	GetStockMovements(context.Context, *dto.GetStockMovementsInput, metadata.RequestMetadata) (*dto.GetStockMovementsResponse, error)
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

func (s *service) CheckStock(ctx context.Context, input *dto.CheckStockInput, md metadata.RequestMetadata) (*dto.CheckStockResponse, error) {
	allAvailable := true
	items := make([]*dto.CheckStockResultItem, len(input.Items))

	for i, item := range input.Items {
		info, err := s.repository.GetVariantStockInfo(ctx, &dto.GetVariantStockInfoParams{
			VariantId: item.VariantId,
		})
		if err != nil {
			if errors.Is(err, ErrVariantNotFound) {
				items[i] = &dto.CheckStockResultItem{
					VariantId: item.VariantId,
					Available: false,
				}
				allAvailable = false
				continue
			}
			if errors.Is(err, ErrVariantNotFound) {
				return nil, s.grpc.NotFound("Biến thể không tồn tại")
			}
			if errors.Is(err, ErrInsufficientStock) {
				return nil, s.grpc.FailedPrecondition("Không đủ tồn kho")
			}
			if errors.Is(err, ErrReserveStockFailed) {
				return nil, s.grpc.FailedPrecondition("Không đủ tồn kho để đặt trước")
			}
			if errors.Is(err, ErrReleaseStockFailed) {
				return nil, s.grpc.FailedPrecondition("Không thể giải phóng tồn kho")
			}
			if errors.Is(err, ErrDeductStockFailed) {
				return nil, s.grpc.FailedPrecondition("Không thể trừ tồn kho")
			}
			if errors.Is(err, ErrReturnStockFailed) {
				return nil, s.grpc.FailedPrecondition("Không thể hoàn tồn kho")
			}
			if errors.Is(err, ErrStockMovementFailed) {
				return nil, s.grpc.Internal("Không thể ghi lịch sử biến động tồn kho")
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

	return &dto.CheckStockResponse{
		AllAvailable: allAvailable,
		Items:        items,
	}, nil
}

func (s *service) ReserveStock(ctx context.Context, input *dto.ReserveStockInput, md metadata.RequestMetadata) error {
	for _, item := range input.Items {
		infoBefore, err := s.repository.GetVariantStockInfo(ctx, &dto.GetVariantStockInfoParams{
			VariantId: item.VariantId,
		})
		if err != nil {
			if errors.Is(err, ErrVariantNotFound) {
				return s.grpc.NotFound("Biến thể không tồn tại")
			}
			if errors.Is(err, ErrInsufficientStock) {
				return s.grpc.FailedPrecondition("Không đủ tồn kho")
			}
			if errors.Is(err, ErrReserveStockFailed) {
				return s.grpc.FailedPrecondition("Không đủ tồn kho để đặt trước")
			}
			if errors.Is(err, ErrReleaseStockFailed) {
				return s.grpc.FailedPrecondition("Không thể giải phóng tồn kho")
			}
			if errors.Is(err, ErrDeductStockFailed) {
				return s.grpc.FailedPrecondition("Không thể trừ tồn kho")
			}
			if errors.Is(err, ErrReturnStockFailed) {
				return s.grpc.FailedPrecondition("Không thể hoàn tồn kho")
			}
			if errors.Is(err, ErrStockMovementFailed) {
				return s.grpc.Internal("Không thể ghi lịch sử biến động tồn kho")
			}
			return s.grpc.MapDBToGRPC(err, fmt.Sprintf("Lỗi lấy thông tin tồn kho biến thể %s", item.VariantId))
		}

		result, err := s.repository.ReserveStock(ctx, &dto.ReserveStockParams{
			Delta:     item.Quantity,
			VariantId: item.VariantId,
		})
		if err != nil {
			if errors.Is(err, ErrVariantNotFound) {
				return s.grpc.NotFound("Biến thể không tồn tại")
			}
			if errors.Is(err, ErrInsufficientStock) {
				return s.grpc.FailedPrecondition("Không đủ tồn kho")
			}
			if errors.Is(err, ErrReserveStockFailed) {
				return s.grpc.FailedPrecondition("Không đủ tồn kho để đặt trước")
			}
			if errors.Is(err, ErrReleaseStockFailed) {
				return s.grpc.FailedPrecondition("Không thể giải phóng tồn kho")
			}
			if errors.Is(err, ErrDeductStockFailed) {
				return s.grpc.FailedPrecondition("Không thể trừ tồn kho")
			}
			if errors.Is(err, ErrReturnStockFailed) {
				return s.grpc.FailedPrecondition("Không thể hoàn tồn kho")
			}
			if errors.Is(err, ErrStockMovementFailed) {
				return s.grpc.Internal("Không thể ghi lịch sử biến động tồn kho")
			}
			return s.grpc.MapDBToGRPC(err, "Lỗi đặt trước tồn kho")
		}

		_, err = s.repository.InsertStockMovement(ctx, &dto.InsertStockMovementParams{
			VariantId:           item.VariantId,
			Type:                inventoryEnumV1.StockMovementType_RESERVE,
			Delta:               item.Quantity,
			StockBefore:         infoBefore.Stock,
			StockAfter:          result.Stock,
			ReservedStockBefore: infoBefore.ReservedStock,
			ReservedStockAfter:  result.ReservedStock,
			OrderId:             &input.OrderId,
		})
		if err != nil {
			if errors.Is(err, ErrVariantNotFound) {
				return s.grpc.NotFound("Biến thể không tồn tại")
			}
			if errors.Is(err, ErrInsufficientStock) {
				return s.grpc.FailedPrecondition("Không đủ tồn kho")
			}
			if errors.Is(err, ErrReserveStockFailed) {
				return s.grpc.FailedPrecondition("Không đủ tồn kho để đặt trước")
			}
			if errors.Is(err, ErrReleaseStockFailed) {
				return s.grpc.FailedPrecondition("Không thể giải phóng tồn kho")
			}
			if errors.Is(err, ErrDeductStockFailed) {
				return s.grpc.FailedPrecondition("Không thể trừ tồn kho")
			}
			if errors.Is(err, ErrReturnStockFailed) {
				return s.grpc.FailedPrecondition("Không thể hoàn tồn kho")
			}
			if errors.Is(err, ErrStockMovementFailed) {
				return s.grpc.Internal("Không thể ghi lịch sử biến động tồn kho")
			}
			return s.grpc.MapDBToGRPC(err, "Lỗi ghi lịch sử đặt trước tồn kho")
		}
	}

	return nil
}

func (s *service) ReleaseStock(ctx context.Context, input *dto.ReleaseStockInput, md metadata.RequestMetadata) error {
	for _, item := range input.Items {
		infoBefore, err := s.repository.GetVariantStockInfo(ctx, &dto.GetVariantStockInfoParams{
			VariantId: item.VariantId,
		})
		if err != nil {
			if errors.Is(err, ErrVariantNotFound) {
				return s.grpc.NotFound("Biến thể không tồn tại")
			}
			if errors.Is(err, ErrInsufficientStock) {
				return s.grpc.FailedPrecondition("Không đủ tồn kho")
			}
			if errors.Is(err, ErrReserveStockFailed) {
				return s.grpc.FailedPrecondition("Không đủ tồn kho để đặt trước")
			}
			if errors.Is(err, ErrReleaseStockFailed) {
				return s.grpc.FailedPrecondition("Không thể giải phóng tồn kho")
			}
			if errors.Is(err, ErrDeductStockFailed) {
				return s.grpc.FailedPrecondition("Không thể trừ tồn kho")
			}
			if errors.Is(err, ErrReturnStockFailed) {
				return s.grpc.FailedPrecondition("Không thể hoàn tồn kho")
			}
			if errors.Is(err, ErrStockMovementFailed) {
				return s.grpc.Internal("Không thể ghi lịch sử biến động tồn kho")
			}
			return s.grpc.MapDBToGRPC(err, fmt.Sprintf("Lỗi lấy thông tin tồn kho biến thể %s", item.VariantId))
		}

		result, err := s.repository.ReleaseStock(ctx, &dto.ReleaseStockParams{
			Delta:     item.Quantity,
			VariantId: item.VariantId,
		})
		if err != nil {
			if errors.Is(err, ErrVariantNotFound) {
				return s.grpc.NotFound("Biến thể không tồn tại")
			}
			if errors.Is(err, ErrInsufficientStock) {
				return s.grpc.FailedPrecondition("Không đủ tồn kho")
			}
			if errors.Is(err, ErrReserveStockFailed) {
				return s.grpc.FailedPrecondition("Không đủ tồn kho để đặt trước")
			}
			if errors.Is(err, ErrReleaseStockFailed) {
				return s.grpc.FailedPrecondition("Không thể giải phóng tồn kho")
			}
			if errors.Is(err, ErrDeductStockFailed) {
				return s.grpc.FailedPrecondition("Không thể trừ tồn kho")
			}
			if errors.Is(err, ErrReturnStockFailed) {
				return s.grpc.FailedPrecondition("Không thể hoàn tồn kho")
			}
			if errors.Is(err, ErrStockMovementFailed) {
				return s.grpc.Internal("Không thể ghi lịch sử biến động tồn kho")
			}
			return s.grpc.MapDBToGRPC(err, "Lỗi giải phóng tồn kho")
		}

		_, err = s.repository.InsertStockMovement(ctx, &dto.InsertStockMovementParams{
			VariantId:           item.VariantId,
			Type:                inventoryEnumV1.StockMovementType_RELEASE,
			Delta:               -item.Quantity,
			StockBefore:         infoBefore.Stock,
			StockAfter:          result.Stock,
			ReservedStockBefore: infoBefore.ReservedStock,
			ReservedStockAfter:  result.ReservedStock,
			OrderId:             &input.OrderId,
		})
		if err != nil {
			if errors.Is(err, ErrVariantNotFound) {
				return s.grpc.NotFound("Biến thể không tồn tại")
			}
			if errors.Is(err, ErrInsufficientStock) {
				return s.grpc.FailedPrecondition("Không đủ tồn kho")
			}
			if errors.Is(err, ErrReserveStockFailed) {
				return s.grpc.FailedPrecondition("Không đủ tồn kho để đặt trước")
			}
			if errors.Is(err, ErrReleaseStockFailed) {
				return s.grpc.FailedPrecondition("Không thể giải phóng tồn kho")
			}
			if errors.Is(err, ErrDeductStockFailed) {
				return s.grpc.FailedPrecondition("Không thể trừ tồn kho")
			}
			if errors.Is(err, ErrReturnStockFailed) {
				return s.grpc.FailedPrecondition("Không thể hoàn tồn kho")
			}
			if errors.Is(err, ErrStockMovementFailed) {
				return s.grpc.Internal("Không thể ghi lịch sử biến động tồn kho")
			}
			return s.grpc.MapDBToGRPC(err, "Lỗi ghi lịch sử giải phóng tồn kho")
		}
	}

	return nil
}

func (s *service) DeductStock(ctx context.Context, input *dto.DeductStockInput, md metadata.RequestMetadata) error {
	for _, item := range input.Items {
		infoBefore, err := s.repository.GetVariantStockInfo(ctx, &dto.GetVariantStockInfoParams{
			VariantId: item.VariantId,
		})
		if err != nil {
			if errors.Is(err, ErrVariantNotFound) {
				return s.grpc.NotFound("Biến thể không tồn tại")
			}
			if errors.Is(err, ErrInsufficientStock) {
				return s.grpc.FailedPrecondition("Không đủ tồn kho")
			}
			if errors.Is(err, ErrReserveStockFailed) {
				return s.grpc.FailedPrecondition("Không đủ tồn kho để đặt trước")
			}
			if errors.Is(err, ErrReleaseStockFailed) {
				return s.grpc.FailedPrecondition("Không thể giải phóng tồn kho")
			}
			if errors.Is(err, ErrDeductStockFailed) {
				return s.grpc.FailedPrecondition("Không thể trừ tồn kho")
			}
			if errors.Is(err, ErrReturnStockFailed) {
				return s.grpc.FailedPrecondition("Không thể hoàn tồn kho")
			}
			if errors.Is(err, ErrStockMovementFailed) {
				return s.grpc.Internal("Không thể ghi lịch sử biến động tồn kho")
			}
			return s.grpc.MapDBToGRPC(err, fmt.Sprintf("Lỗi lấy thông tin tồn kho biến thể %s", item.VariantId))
		}

		result, err := s.repository.DeductStock(ctx, &dto.DeductStockParams{
			Delta:     item.Quantity,
			VariantId: item.VariantId,
		})
		if err != nil {
			if errors.Is(err, ErrVariantNotFound) {
				return s.grpc.NotFound("Biến thể không tồn tại")
			}
			if errors.Is(err, ErrInsufficientStock) {
				return s.grpc.FailedPrecondition("Không đủ tồn kho")
			}
			if errors.Is(err, ErrReserveStockFailed) {
				return s.grpc.FailedPrecondition("Không đủ tồn kho để đặt trước")
			}
			if errors.Is(err, ErrReleaseStockFailed) {
				return s.grpc.FailedPrecondition("Không thể giải phóng tồn kho")
			}
			if errors.Is(err, ErrDeductStockFailed) {
				return s.grpc.FailedPrecondition("Không thể trừ tồn kho")
			}
			if errors.Is(err, ErrReturnStockFailed) {
				return s.grpc.FailedPrecondition("Không thể hoàn tồn kho")
			}
			if errors.Is(err, ErrStockMovementFailed) {
				return s.grpc.Internal("Không thể ghi lịch sử biến động tồn kho")
			}
			return s.grpc.MapDBToGRPC(err, "Lỗi trừ tồn kho")
		}

		_, err = s.repository.InsertStockMovement(ctx, &dto.InsertStockMovementParams{
			VariantId:           item.VariantId,
			Type:                inventoryEnumV1.StockMovementType_DEDUCT,
			Delta:               -item.Quantity,
			StockBefore:         infoBefore.Stock,
			StockAfter:          result.Stock,
			ReservedStockBefore: infoBefore.ReservedStock,
			ReservedStockAfter:  result.ReservedStock,
			OrderId:             &input.OrderId,
		})
		if err != nil {
			if errors.Is(err, ErrVariantNotFound) {
				return s.grpc.NotFound("Biến thể không tồn tại")
			}
			if errors.Is(err, ErrInsufficientStock) {
				return s.grpc.FailedPrecondition("Không đủ tồn kho")
			}
			if errors.Is(err, ErrReserveStockFailed) {
				return s.grpc.FailedPrecondition("Không đủ tồn kho để đặt trước")
			}
			if errors.Is(err, ErrReleaseStockFailed) {
				return s.grpc.FailedPrecondition("Không thể giải phóng tồn kho")
			}
			if errors.Is(err, ErrDeductStockFailed) {
				return s.grpc.FailedPrecondition("Không thể trừ tồn kho")
			}
			if errors.Is(err, ErrReturnStockFailed) {
				return s.grpc.FailedPrecondition("Không thể hoàn tồn kho")
			}
			if errors.Is(err, ErrStockMovementFailed) {
				return s.grpc.Internal("Không thể ghi lịch sử biến động tồn kho")
			}
			return s.grpc.MapDBToGRPC(err, "Lỗi ghi lịch sử trừ tồn kho")
		}
	}

	return nil
}

func (s *service) ReturnStock(ctx context.Context, input *dto.ReturnStockInput, md metadata.RequestMetadata) error {
	for _, item := range input.Items {
		infoBefore, err := s.repository.GetVariantStockInfo(ctx, &dto.GetVariantStockInfoParams{
			VariantId: item.VariantId,
		})
		if err != nil {
			if errors.Is(err, ErrVariantNotFound) {
				return s.grpc.NotFound("Biến thể không tồn tại")
			}
			if errors.Is(err, ErrInsufficientStock) {
				return s.grpc.FailedPrecondition("Không đủ tồn kho")
			}
			if errors.Is(err, ErrReserveStockFailed) {
				return s.grpc.FailedPrecondition("Không đủ tồn kho để đặt trước")
			}
			if errors.Is(err, ErrReleaseStockFailed) {
				return s.grpc.FailedPrecondition("Không thể giải phóng tồn kho")
			}
			if errors.Is(err, ErrDeductStockFailed) {
				return s.grpc.FailedPrecondition("Không thể trừ tồn kho")
			}
			if errors.Is(err, ErrReturnStockFailed) {
				return s.grpc.FailedPrecondition("Không thể hoàn tồn kho")
			}
			if errors.Is(err, ErrStockMovementFailed) {
				return s.grpc.Internal("Không thể ghi lịch sử biến động tồn kho")
			}
			return s.grpc.MapDBToGRPC(err, fmt.Sprintf("Lỗi lấy thông tin tồn kho biến thể %s", item.VariantId))
		}

		result, err := s.repository.ReturnStock(ctx, &dto.ReturnStockParams{
			Delta:     item.Quantity,
			VariantId: item.VariantId,
		})
		if err != nil {
			if errors.Is(err, ErrVariantNotFound) {
				return s.grpc.NotFound("Biến thể không tồn tại")
			}
			if errors.Is(err, ErrInsufficientStock) {
				return s.grpc.FailedPrecondition("Không đủ tồn kho")
			}
			if errors.Is(err, ErrReserveStockFailed) {
				return s.grpc.FailedPrecondition("Không đủ tồn kho để đặt trước")
			}
			if errors.Is(err, ErrReleaseStockFailed) {
				return s.grpc.FailedPrecondition("Không thể giải phóng tồn kho")
			}
			if errors.Is(err, ErrDeductStockFailed) {
				return s.grpc.FailedPrecondition("Không thể trừ tồn kho")
			}
			if errors.Is(err, ErrReturnStockFailed) {
				return s.grpc.FailedPrecondition("Không thể hoàn tồn kho")
			}
			if errors.Is(err, ErrStockMovementFailed) {
				return s.grpc.Internal("Không thể ghi lịch sử biến động tồn kho")
			}
			return s.grpc.MapDBToGRPC(err, "Lỗi hoàn tồn kho")
		}

		_, err = s.repository.InsertStockMovement(ctx, &dto.InsertStockMovementParams{
			VariantId:           item.VariantId,
			Type:                inventoryEnumV1.StockMovementType_RETURN,
			Delta:               item.Quantity,
			StockBefore:         infoBefore.Stock,
			StockAfter:          result.Stock,
			ReservedStockBefore: infoBefore.ReservedStock,
			ReservedStockAfter:  result.ReservedStock,
			OrderId:             &input.OrderId,
			Note:                input.Note,
		})
		if err != nil {
			if errors.Is(err, ErrVariantNotFound) {
				return s.grpc.NotFound("Biến thể không tồn tại")
			}
			if errors.Is(err, ErrInsufficientStock) {
				return s.grpc.FailedPrecondition("Không đủ tồn kho")
			}
			if errors.Is(err, ErrReserveStockFailed) {
				return s.grpc.FailedPrecondition("Không đủ tồn kho để đặt trước")
			}
			if errors.Is(err, ErrReleaseStockFailed) {
				return s.grpc.FailedPrecondition("Không thể giải phóng tồn kho")
			}
			if errors.Is(err, ErrDeductStockFailed) {
				return s.grpc.FailedPrecondition("Không thể trừ tồn kho")
			}
			if errors.Is(err, ErrReturnStockFailed) {
				return s.grpc.FailedPrecondition("Không thể hoàn tồn kho")
			}
			if errors.Is(err, ErrStockMovementFailed) {
				return s.grpc.Internal("Không thể ghi lịch sử biến động tồn kho")
			}
			return s.grpc.MapDBToGRPC(err, "Lỗi ghi lịch sử hoàn tồn kho")
		}
	}

	return nil
}

func (s *service) GetStockInfo(ctx context.Context, input *dto.GetStockInfoInput, md metadata.RequestMetadata) (*dto.GetStockInfoResponse, error) {
	result, err := s.repository.GetVariantStockInfo(ctx, &dto.GetVariantStockInfoParams{
		VariantId: input.VariantId,
	})
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return nil, s.grpc.NotFound("Biến thể không tồn tại")
		}
		if errors.Is(err, ErrInsufficientStock) {
			return nil, s.grpc.FailedPrecondition("Không đủ tồn kho")
		}
		if errors.Is(err, ErrReserveStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không đủ tồn kho để đặt trước")
		}
		if errors.Is(err, ErrReleaseStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể giải phóng tồn kho")
		}
		if errors.Is(err, ErrDeductStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể trừ tồn kho")
		}
		if errors.Is(err, ErrReturnStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể hoàn tồn kho")
		}
		if errors.Is(err, ErrStockMovementFailed) {
			return nil, s.grpc.Internal("Không thể ghi lịch sử biến động tồn kho")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy thông tin tồn kho")
	}

	return &dto.GetStockInfoResponse{
		StockInfo: &dto.StockInfo{
			VariantId:         result.VariantId,
			Stock:             result.Stock,
			ReservedStock:     result.ReservedStock,
			LowStockThreshold: result.LowStockThreshold,
			AllowPreOrder:     result.AllowPreOrder,
			IsLowStock:        result.Stock-result.ReservedStock <= result.LowStockThreshold,
		},
	}, nil
}

func (s *service) UpdateStock(ctx context.Context, input *dto.UpdateStockInput, md metadata.RequestMetadata) (*dto.UpdateStockResponse, error) {
	infoBefore, err := s.repository.GetVariantStockInfo(ctx, &dto.GetVariantStockInfoParams{
		VariantId: input.VariantId,
	})
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return nil, s.grpc.NotFound("Biến thể không tồn tại")
		}
		if errors.Is(err, ErrInsufficientStock) {
			return nil, s.grpc.FailedPrecondition("Không đủ tồn kho")
		}
		if errors.Is(err, ErrReserveStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không đủ tồn kho để đặt trước")
		}
		if errors.Is(err, ErrReleaseStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể giải phóng tồn kho")
		}
		if errors.Is(err, ErrDeductStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể trừ tồn kho")
		}
		if errors.Is(err, ErrReturnStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể hoàn tồn kho")
		}
		if errors.Is(err, ErrStockMovementFailed) {
			return nil, s.grpc.Internal("Không thể ghi lịch sử biến động tồn kho")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy thông tin tồn kho")
	}

	result, err := s.repository.UpdateVariantStock(ctx, &dto.UpdateVariantStockParams{
		Stock:     input.Stock,
		VariantId: input.VariantId,
	})
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return nil, s.grpc.NotFound("Biến thể không tồn tại")
		}
		if errors.Is(err, ErrInsufficientStock) {
			return nil, s.grpc.FailedPrecondition("Không đủ tồn kho")
		}
		if errors.Is(err, ErrReserveStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không đủ tồn kho để đặt trước")
		}
		if errors.Is(err, ErrReleaseStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể giải phóng tồn kho")
		}
		if errors.Is(err, ErrDeductStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể trừ tồn kho")
		}
		if errors.Is(err, ErrReturnStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể hoàn tồn kho")
		}
		if errors.Is(err, ErrStockMovementFailed) {
			return nil, s.grpc.Internal("Không thể ghi lịch sử biến động tồn kho")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi cập nhật tồn kho")
	}

	_, err = s.repository.InsertStockMovement(ctx, &dto.InsertStockMovementParams{
		VariantId:           input.VariantId,
		Type:                inventoryEnumV1.StockMovementType_ADJUSTMENT,
		Delta:               input.Stock - infoBefore.Stock,
		StockBefore:         infoBefore.Stock,
		StockAfter:          result.Stock,
		ReservedStockBefore: infoBefore.ReservedStock,
		ReservedStockAfter:  result.ReservedStock,
		Note:                input.Note,
	})
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return nil, s.grpc.NotFound("Biến thể không tồn tại")
		}
		if errors.Is(err, ErrInsufficientStock) {
			return nil, s.grpc.FailedPrecondition("Không đủ tồn kho")
		}
		if errors.Is(err, ErrReserveStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không đủ tồn kho để đặt trước")
		}
		if errors.Is(err, ErrReleaseStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể giải phóng tồn kho")
		}
		if errors.Is(err, ErrDeductStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể trừ tồn kho")
		}
		if errors.Is(err, ErrReturnStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể hoàn tồn kho")
		}
		if errors.Is(err, ErrStockMovementFailed) {
			return nil, s.grpc.Internal("Không thể ghi lịch sử biến động tồn kho")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi ghi lịch sử điều chỉnh tồn kho")
	}

	return &dto.UpdateStockResponse{
		StockInfo: &dto.StockInfo{
			VariantId:         result.VariantId,
			Stock:             result.Stock,
			ReservedStock:     result.ReservedStock,
			LowStockThreshold: result.LowStockThreshold,
			AllowPreOrder:     result.AllowPreOrder,
			IsLowStock:        result.Stock-result.ReservedStock <= result.LowStockThreshold,
		},
	}, nil
}

func (s *service) SetLowStockThreshold(ctx context.Context, input *dto.SetLowStockThresholdInput, md metadata.RequestMetadata) (*dto.SetLowStockThresholdResponse, error) {
	result, err := s.repository.SetLowStockThreshold(ctx, &dto.SetLowStockThresholdParams{
		Threshold: input.Threshold,
		VariantId: input.VariantId,
	})
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return nil, s.grpc.NotFound("Biến thể không tồn tại")
		}
		if errors.Is(err, ErrInsufficientStock) {
			return nil, s.grpc.FailedPrecondition("Không đủ tồn kho")
		}
		if errors.Is(err, ErrReserveStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không đủ tồn kho để đặt trước")
		}
		if errors.Is(err, ErrReleaseStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể giải phóng tồn kho")
		}
		if errors.Is(err, ErrDeductStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể trừ tồn kho")
		}
		if errors.Is(err, ErrReturnStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể hoàn tồn kho")
		}
		if errors.Is(err, ErrStockMovementFailed) {
			return nil, s.grpc.Internal("Không thể ghi lịch sử biến động tồn kho")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi cập nhật ngưỡng tồn kho thấp")
	}

	return &dto.SetLowStockThresholdResponse{
		StockInfo: &dto.StockInfo{
			VariantId:         result.VariantId,
			Stock:             result.Stock,
			ReservedStock:     result.ReservedStock,
			LowStockThreshold: result.LowStockThreshold,
			AllowPreOrder:     result.AllowPreOrder,
			IsLowStock:        result.Stock-result.ReservedStock <= result.LowStockThreshold,
		},
	}, nil
}

func (s *service) SetAllowPreOrder(ctx context.Context, input *dto.SetAllowPreOrderInput, md metadata.RequestMetadata) (*dto.SetAllowPreOrderResponse, error) {
	result, err := s.repository.SetAllowPreOrder(ctx, &dto.SetAllowPreOrderParams{
		Allow:     input.AllowPreOrder,
		VariantId: input.VariantId,
	})
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return nil, s.grpc.NotFound("Biến thể không tồn tại")
		}
		if errors.Is(err, ErrInsufficientStock) {
			return nil, s.grpc.FailedPrecondition("Không đủ tồn kho")
		}
		if errors.Is(err, ErrReserveStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không đủ tồn kho để đặt trước")
		}
		if errors.Is(err, ErrReleaseStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể giải phóng tồn kho")
		}
		if errors.Is(err, ErrDeductStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể trừ tồn kho")
		}
		if errors.Is(err, ErrReturnStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể hoàn tồn kho")
		}
		if errors.Is(err, ErrStockMovementFailed) {
			return nil, s.grpc.Internal("Không thể ghi lịch sử biến động tồn kho")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi cập nhật cho phép đặt trước")
	}

	return &dto.SetAllowPreOrderResponse{
		StockInfo: &dto.StockInfo{
			VariantId:         result.VariantId,
			Stock:             result.Stock,
			ReservedStock:     result.ReservedStock,
			LowStockThreshold: result.LowStockThreshold,
			AllowPreOrder:     result.AllowPreOrder,
			IsLowStock:        result.Stock-result.ReservedStock <= result.LowStockThreshold,
		},
	}, nil
}

func (s *service) ListLowStockVariants(ctx context.Context, input *dto.ListLowStockVariantsInput, md metadata.RequestMetadata) (*dto.ListLowStockVariantsResponse, error) {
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

	results, err := s.repository.ListLowStockVariants(ctx, &dto.ListLowStockVariantsParams{
		Offset: offset,
		Limit:  limit,
	})
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return nil, s.grpc.NotFound("Biến thể không tồn tại")
		}
		if errors.Is(err, ErrInsufficientStock) {
			return nil, s.grpc.FailedPrecondition("Không đủ tồn kho")
		}
		if errors.Is(err, ErrReserveStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không đủ tồn kho để đặt trước")
		}
		if errors.Is(err, ErrReleaseStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể giải phóng tồn kho")
		}
		if errors.Is(err, ErrDeductStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể trừ tồn kho")
		}
		if errors.Is(err, ErrReturnStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể hoàn tồn kho")
		}
		if errors.Is(err, ErrStockMovementFailed) {
			return nil, s.grpc.Internal("Không thể ghi lịch sử biến động tồn kho")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy danh sách biến thể tồn kho thấp")
	}

	totalItems, err := s.repository.CountLowStockVariants(ctx)
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return nil, s.grpc.NotFound("Biến thể không tồn tại")
		}
		if errors.Is(err, ErrInsufficientStock) {
			return nil, s.grpc.FailedPrecondition("Không đủ tồn kho")
		}
		if errors.Is(err, ErrReserveStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không đủ tồn kho để đặt trước")
		}
		if errors.Is(err, ErrReleaseStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể giải phóng tồn kho")
		}
		if errors.Is(err, ErrDeductStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể trừ tồn kho")
		}
		if errors.Is(err, ErrReturnStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể hoàn tồn kho")
		}
		if errors.Is(err, ErrStockMovementFailed) {
			return nil, s.grpc.Internal("Không thể ghi lịch sử biến động tồn kho")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi đếm biến thể tồn kho thấp")
	}

	items := make([]*dto.StockInfo, len(results))
	for i, result := range results {
		items[i] = &dto.StockInfo{
			VariantId:         result.VariantId,
			Stock:             result.Stock,
			ReservedStock:     result.ReservedStock,
			LowStockThreshold: result.LowStockThreshold,
			AllowPreOrder:     result.AllowPreOrder,
			IsLowStock:        true,
		}
	}

	return &dto.ListLowStockVariantsResponse{
		Items: items,
		PaginationResponse: &grpcDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  totalItems,
			TotalPages:  (totalItems + limit - 1) / limit,
		},
	}, nil
}

func (s *service) GetStockMovements(ctx context.Context, input *dto.GetStockMovementsInput, md metadata.RequestMetadata) (*dto.GetStockMovementsResponse, error) {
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

	results, err := s.repository.ListStockMovementsByVariantId(ctx, &dto.ListStockMovementsByVariantIdParams{
		VariantId: input.VariantId,
		Offset:    offset,
		Limit:     limit,
	})
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return nil, s.grpc.NotFound("Biến thể không tồn tại")
		}
		if errors.Is(err, ErrInsufficientStock) {
			return nil, s.grpc.FailedPrecondition("Không đủ tồn kho")
		}
		if errors.Is(err, ErrReserveStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không đủ tồn kho để đặt trước")
		}
		if errors.Is(err, ErrReleaseStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể giải phóng tồn kho")
		}
		if errors.Is(err, ErrDeductStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể trừ tồn kho")
		}
		if errors.Is(err, ErrReturnStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể hoàn tồn kho")
		}
		if errors.Is(err, ErrStockMovementFailed) {
			return nil, s.grpc.Internal("Không thể ghi lịch sử biến động tồn kho")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy lịch sử biến động tồn kho")
	}

	totalItems, err := s.repository.CountStockMovementsByVariantId(ctx, &dto.CountStockMovementsByVariantIdParams{
		VariantId: input.VariantId,
	})
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return nil, s.grpc.NotFound("Biến thể không tồn tại")
		}
		if errors.Is(err, ErrInsufficientStock) {
			return nil, s.grpc.FailedPrecondition("Không đủ tồn kho")
		}
		if errors.Is(err, ErrReserveStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không đủ tồn kho để đặt trước")
		}
		if errors.Is(err, ErrReleaseStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể giải phóng tồn kho")
		}
		if errors.Is(err, ErrDeductStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể trừ tồn kho")
		}
		if errors.Is(err, ErrReturnStockFailed) {
			return nil, s.grpc.FailedPrecondition("Không thể hoàn tồn kho")
		}
		if errors.Is(err, ErrStockMovementFailed) {
			return nil, s.grpc.Internal("Không thể ghi lịch sử biến động tồn kho")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi đếm lịch sử biến động tồn kho")
	}

	movements := make([]*dto.StockMovement, len(results))
	for i, result := range results {
		movements[i] = &dto.StockMovement{
			MovementId:          result.MovementId,
			VariantId:           result.VariantId,
			Type:                result.Type,
			Delta:               result.Delta,
			StockBefore:         result.StockBefore,
			StockAfter:          result.StockAfter,
			ReservedStockBefore: result.ReservedStockBefore,
			ReservedStockAfter:  result.ReservedStockAfter,
			OrderId:             result.OrderId,
			Note:                result.Note,
			CreatedAt:           result.CreatedAt,
		}
	}

	return &dto.GetStockMovementsResponse{
		Movements: movements,
		PaginationResponse: &grpcDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  totalItems,
			TotalPages:  (totalItems + limit - 1) / limit,
		},
	}, nil
}
