package v1

import (
	"context"

	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
	"github.com/google/uuid"
	"google.golang.org/grpc"
)

type Client interface {
	GetProductsByIds(ctx context.Context, productIds []uuid.UUID) (*GetProductsByIdsResponse, error)
}

type Product struct {
	ProductId uuid.UUID
	Name      string
}

type Variant struct {
	VariantId uuid.UUID
	ProductId uuid.UUID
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

type client struct {
	product productv1.ProductInternalServiceClient
}

func NewClient(cc *grpc.ClientConn) Client {
	return &client{product: productv1.NewProductInternalServiceClient(cc)}
}

func (c *client) GetProductsByIds(ctx context.Context, productIds []uuid.UUID) (*GetProductsByIdsResponse, error) {
	ids := make([]string, 0, len(productIds))
	for _, id := range productIds {
		ids = append(ids, id.String())
	}

	res, err := c.product.GetProductsByIds(ctx, &productv1.GetProductsByIdsRequest{ProductIds: ids})
	if err != nil {
		return nil, err
	}

	products := make([]*ProductWithVariants, 0, len(res.GetProducts()))
	for _, item := range res.GetProducts() {
		p := item.GetProduct()
		productId, _ := uuid.Parse(p.GetProductId())
		product := &Product{
			ProductId: productId,
			Name:      p.GetName(),
		}

		variants := make([]*Variant, 0, len(item.GetVariants()))
		for _, v := range item.GetVariants() {
			variantId, _ := uuid.Parse(v.GetVariantId())
			variantProductId, _ := uuid.Parse(v.GetProductId())
			variants = append(variants, &Variant{
				VariantId: variantId,
				ProductId: variantProductId,
				Sku:       v.GetSku(),
				Price:     v.GetPrice(),
				Images:    v.GetImages(),
			})
		}

		products = append(products, &ProductWithVariants{
			Product:  product,
			Variants: variants,
		})
	}

	return &GetProductsByIdsResponse{Products: products}, nil
}
