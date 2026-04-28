package dto

import (
	"time"

	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type CreateVariantResponse struct {
	Variant *Variant
}

type GetVariantResponse struct {
	Variant *Variant
}

type ListVariantsResponse struct {
	Variants           []*Variant
	PaginationResponse *grpcDto.PaginationResponse
}

type UpdateVariantResponse struct {
	Variant *Variant
}

type GetVariantsByIdsResponse struct {
	Variants []*Variant
}

type Variant struct {
	VariantId         uuid.UUID
	ProductId         uuid.UUID
	Sku               string
	Name              string
	Price             int64
	Images            []string
	Attributes        map[string]string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	Stock             int64
	ReservedStock     int64
	LowStockThreshold int64
	AllowPreOrder     bool
}
