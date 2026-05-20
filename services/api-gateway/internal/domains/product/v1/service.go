package v1

import "context"

type Service interface {
	ListProducts(ctx context.Context, input *ListProductsInput) (*ListProductsResult, error)
	CreateProduct(ctx context.Context, input *CreateProductInput) (*CreateProductResult, error)
	GetProductById(ctx context.Context, input *GetProductByIdInput) (*GetProductByIdResult, error)
	GetProductBySlug(ctx context.Context, input *GetProductBySlugInput) (*GetProductBySlugResult, error)
	UpdateProduct(ctx context.Context, input *UpdateProductInput) (*UpdateProductResult, error)
	DeleteProduct(ctx context.Context, input *DeleteProductInput) error
	VirtualTryOn(ctx context.Context, input *VirtualTryOnInput) (*VirtualTryOnResult, error)
	SearchProducts(ctx context.Context, input *SearchProductsInput) (*SearchProductsResult, error)
	AutocompleteProducts(ctx context.Context, input *AutocompleteProductsInput) (*AutocompleteProductsResult, error)
}

type ServiceDeps struct {
	Client Client
}

type service struct {
	client Client
}

func NewService(deps ServiceDeps) Service {
	return &service{
		client: deps.Client,
	}
}

func (s *service) ListProducts(ctx context.Context, input *ListProductsInput) (*ListProductsResult, error) {
	return s.client.ListProducts(ctx, input)
}

func (s *service) CreateProduct(ctx context.Context, input *CreateProductInput) (*CreateProductResult, error) {
	return s.client.CreateProduct(ctx, input)
}

func (s *service) GetProductById(ctx context.Context, input *GetProductByIdInput) (*GetProductByIdResult, error) {
	return s.client.GetProductById(ctx, input)
}

func (s *service) GetProductBySlug(ctx context.Context, input *GetProductBySlugInput) (*GetProductBySlugResult, error) {
	return s.client.GetProductBySlug(ctx, input)
}

func (s *service) UpdateProduct(ctx context.Context, input *UpdateProductInput) (*UpdateProductResult, error) {
	return s.client.UpdateProduct(ctx, input)
}

func (s *service) DeleteProduct(ctx context.Context, input *DeleteProductInput) error {
	return s.client.DeleteProduct(ctx, input)
}

func (s *service) VirtualTryOn(ctx context.Context, input *VirtualTryOnInput) (*VirtualTryOnResult, error) {
	return s.client.VirtualTryOn(ctx, input)
}

func (s *service) SearchProducts(ctx context.Context, input *SearchProductsInput) (*SearchProductsResult, error) {
	return s.client.SearchProducts(ctx, input)
}

func (s *service) AutocompleteProducts(ctx context.Context, input *AutocompleteProductsInput) (*AutocompleteProductsResult, error) {
	return s.client.AutocompleteProducts(ctx, input)
}
