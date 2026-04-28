package dto

import (
	"time"

	flashSaleEnumV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/flash_sale/v1/enum"
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type CreateFlashSaleInput struct {
	Name        string
	Description *string
	StartTime   time.Time
	EndTime     time.Time
	Items       []*FlashSaleItemInput
}

type FlashSaleItemInput struct {
	VariantId  uuid.UUID
	FlashPrice int64
	StockLimit int64
}

type UpdateFlashSaleInput struct {
	FlashSaleId uuid.UUID
	Name        *string
	Description *string
	StartTime   *string
	EndTime     *string
	IsActive    *bool
	Items       []*FlashSaleItemInput
}

type GetFlashSaleByIdInput struct {
	FlashSaleId uuid.UUID
}

type ListFlashSalesInput struct {
	PaginationRequest *grpcDto.PaginationRequest
	Status            *flashSaleEnumV1.FlashSaleStatus
}

type DeleteFlashSaleInput struct {
	FlashSaleId uuid.UUID
}

type GetFlashSalePricesInput struct {
	VariantIds []uuid.UUID
}

type IncrementFlashSaleItemSoldCountInput struct {
	FlashSaleId uuid.UUID
	VariantId   uuid.UUID
	Quantity    int64
	OrderId     *uuid.UUID
}
