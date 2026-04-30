package v1

import (
	"context"

	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
	"github.com/google/uuid"
	"google.golang.org/grpc"
)

type Client interface {
	GetProductsByIds(ctx context.Context, productIds []uuid.UUID) (*GetProductsByIdsResponse, error)
	GetVariantsByIds(ctx context.Context, variantIds []uuid.UUID) (*GetVariantsByIdsResponse, error)
}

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

type client struct {
	product productv1.ProductInternalServiceClient
	variant productv1.VariantInternalServiceClient
}

func NewClient(cc *grpc.ClientConn) Client {
	return &client{
		product: productv1.NewProductInternalServiceClient(cc),
		variant: productv1.NewVariantInternalServiceClient(cc),
	}
}

func (c *client) GetProductsByIds(ctx context.Context, productIds []uuid.UUID) (*GetProductsByIdsResponse, error) {
	ids := make([]string, 0, len(productIds))
	for _, id := range productIds {
		if id == uuid.Nil {
			continue
		}
		ids = append(ids, id.String())
	}

	res, err := c.product.GetProductsByIds(ctx, &productv1.GetProductsByIdsRequest{ProductIds: ids})
	if err != nil {
		return nil, err
	}

	products := make([]*ProductWithVariants, 0, len(res.GetProducts()))
	for _, item := range res.GetProducts() {
		p := item.GetProduct()
		productId, err := uuid.Parse(p.GetProductId())
		if err != nil {
			continue
		}

		product := &Product{
			ProductId: productId,
			Name:      p.GetName(),
		}

		variants := make([]*Variant, 0, len(item.GetVariants()))
		for _, v := range item.GetVariants() {
			variantId, err := uuid.Parse(v.GetVariantId())
			if err != nil {
				continue
			}

			variantProductId, err := uuid.Parse(v.GetProductId())
			if err != nil {
				continue
			}

			variants = append(variants, &Variant{
				VariantId: variantId,
				ProductId: variantProductId,
				Name:      v.GetName(),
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

func (c *client) GetVariantsByIds(ctx context.Context, variantIds []uuid.UUID) (*GetVariantsByIdsResponse, error) {
	ids := make([]string, 0, len(variantIds))
	for _, id := range variantIds {
		if id == uuid.Nil {
			continue
		}
		ids = append(ids, id.String())
	}

	res, err := c.variant.GetVariantsByIds(ctx, &productv1.GetVariantsByIdsRequest{VariantIds: ids})
	if err != nil {
		return nil, err
	}

	variants := make([]*Variant, 0, len(res.GetVariants()))
	for _, v := range res.GetVariants() {
		variantId, err := uuid.Parse(v.GetVariantId())
		if err != nil {
			continue
		}

		productId, err := uuid.Parse(v.GetProductId())
		if err != nil {
			continue
		}

		variants = append(variants, &Variant{
			VariantId: variantId,
			ProductId: productId,
			Name:      v.GetName(),
			Sku:       v.GetSku(),
			Price:     v.GetPrice(),
			Images:    v.GetImages(),
		})
	}

	return &GetVariantsByIdsResponse{Variants: variants}, nil
}
