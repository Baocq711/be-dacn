package dto

import (
	"time"

	flashSaleEnumV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/flash_sale/v1/enum"
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
)

type CreateFlashSaleRequest struct {
	Name        string                  `field:"name" validate:"required,min=1,max=255" mod:"trim"`
	Description *string                 `field:"description" validate:"omitempty,max=1000" mod:"trim"`
	StartTime   time.Time               `field:"startTime" validate:"required"`
	EndTime     time.Time               `field:"endTime" validate:"required"`
	Items       []*FlashSaleItemRequest `field:"items" validate:"required,min=1,dive"`
}

type FlashSaleItemRequest struct {
	VariantId  string `field:"variantId" validate:"required,uuidv7" mod:"trim"`
	FlashPrice int64  `field:"flashPrice" validate:"gt=0"`
	StockLimit int64  `field:"stockLimit" validate:"gt=0"`
}

type UpdateFlashSaleRequest struct {
	FlashSaleId string                  `field:"flashSaleId" validate:"required,uuidv7" mod:"trim"`
	Name        *string                 `field:"name" validate:"omitempty,min=1,max=255" mod:"trim"`
	Description *string                 `field:"description" validate:"omitempty,max=1000" mod:"trim"`
	StartTime   *string                 `field:"startTime" validate:"omitempty" mod:"trim"`
	EndTime     *string                 `field:"endTime" validate:"omitempty" mod:"trim"`
	IsActive    *bool                   `field:"isActive" validate:"omitempty"`
	Items       []*FlashSaleItemRequest `field:"items" validate:"omitempty,dive"`
}

type GetFlashSaleByIdRequest struct {
	FlashSaleId string `field:"flashSaleId" validate:"required,uuidv7" mod:"trim"`
}

type ListFlashSalesRequest struct {
	PaginationRequest *grpcDto.PaginationRequest       `field:"paginationRequest"`
	Status            *flashSaleEnumV1.FlashSaleStatus `field:"status" validate:"omitempty,oneof=1 2 3"`
}

type DeleteFlashSaleRequest struct {
	FlashSaleId string `field:"flashSaleId" validate:"required,uuidv7" mod:"trim"`
}

type GetFlashSalePricesRequest struct {
	VariantIds []string `field:"variantIds" validate:"required,min=1,dive,uuidv7"`
}

type IncrementFlashSaleItemSoldCountRequest struct {
	FlashSaleId string  `field:"flashSaleId" validate:"required,uuidv7" mod:"trim"`
	VariantId   string  `field:"variantId" validate:"required,uuidv7" mod:"trim"`
	Quantity    int64   `field:"quantity" validate:"gt=0"`
	OrderId     *string `field:"orderId" validate:"omitempty,uuidv7" mod:"trim"`
}
