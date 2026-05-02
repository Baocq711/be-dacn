package v1

import "github.com/google/uuid"

type Product struct {
	ProductId uuid.UUID
	Name      string
}

type Variant struct {
	VariantId uuid.UUID
	ProductId uuid.UUID
	Name      string
	Sku       string
	Price     int64
	Images    []string
}

type ProductWithVariants struct {
	Product  *Product
	Variants []*Variant
}

type GetProductsByIdsResponse struct {
	Products []*ProductWithVariants
}

type GetVariantsByIdsResponse struct {
	Variants []*Variant
}
