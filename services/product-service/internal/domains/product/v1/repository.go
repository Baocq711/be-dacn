package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/product-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/product-service/internal/domains/product/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/db"
	"github.com/google/uuid"
)

type Repository interface {
	CheckProductExists(context.Context, *dto.CheckProductExistsParams) (bool, error)
	CheckProductSlugExists(context.Context, *dto.CheckProductSlugExistsParams) (bool, error)
	CountProducts(context.Context, *dto.CountProductsParams) (int64, error)
	CreateProduct(context.Context, *dto.CreateProductParams) (*dto.CreateProductResult, error)
	DeleteProduct(context.Context, *dto.DeleteProductParams) error
	GetAllProducts(context.Context, *dto.GetAllProductsParams) ([]*dto.GetAllProductsResult, error)
	GetProductById(context.Context, *dto.GetProductByIdParams) (*dto.GetProductByIdResult, error)
	GetProductBySlug(context.Context, *dto.GetProductBySlugParams) (*dto.GetProductBySlugResult, error)
	GetProductsByIds(context.Context, *dto.GetProductsByIdsParams) ([]*dto.GetProductsByIdsResult, error)
	UpdateProduct(context.Context, *dto.UpdateProductParams) (*dto.UpdateProductResult, error)
	CreateVirtualTryOn(context.Context, *dto.CreateVirtualTryOnParams) (*dto.CreateVirtualTryOnResult, error)
	SearchProducts(context.Context, *dto.SearchProductsParams) ([]*dto.SearchProductsResult, error)
	CountSearchProducts(context.Context, *dto.CountSearchProductsParams) (int64, error)
	AutocompleteProducts(context.Context, *dto.AutocompleteProductsParams) ([]*dto.AutocompleteProductsResult, error)
}

type repository struct {
	q      sqlc.Querier
	mapper dto.RepositoryMapper
}

func NewRepository(q sqlc.Querier, mapper dto.RepositoryMapper) Repository {
	return &repository{
		q:      q,
		mapper: mapper,
	}
}

func (r *repository) CheckProductExists(ctx context.Context, params *dto.CheckProductExistsParams) (bool, error) {
	res, err := r.q.CheckProductExists(ctx, r.mapper.ToCheckProductExistsParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return false, dbError
	}

	return res, nil
}

func (r *repository) CheckProductSlugExists(ctx context.Context, params *dto.CheckProductSlugExistsParams) (bool, error) {
	res, err := r.q.CheckProductSlugExists(ctx, r.mapper.ToCheckProductSlugExistsParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return false, dbError
	}

	return res, nil
}

func (r *repository) CountProducts(ctx context.Context, params *dto.CountProductsParams) (int64, error) {
	res, err := r.q.CountProducts(ctx, r.mapper.ToCountProductsParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return 0, dbError
	}

	return res, nil
}

func (r *repository) CreateProduct(ctx context.Context, params *dto.CreateProductParams) (*dto.CreateProductResult, error) {
	if params.ProductId == nil || *params.ProductId == uuid.Nil {
		newProductId, _ := uuid.NewV7()
		params.ProductId = &newProductId
	}

	res, err := r.q.CreateProduct(ctx, r.mapper.ToCreateProductParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrUniqueViolation) {
			return nil, ErrProductSlugAlreadyExists
		}
		return nil, dbError
	}

	return r.mapper.ToCreateProductResult(res), nil
}

func (r *repository) DeleteProduct(ctx context.Context, params *dto.DeleteProductParams) error {
	_, err := r.q.GetProductById(ctx, r.mapper.ToGetProductByIdParams(&dto.GetProductByIdParams{
		ProductId: params.ProductId,
	}))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return ErrProductNotFound
		}
		return dbError
	}

	return db.HandleDBError(r.q.DeleteProduct(ctx, r.mapper.ToDeleteProductParams(params)))
}

func (r *repository) GetAllProducts(ctx context.Context, params *dto.GetAllProductsParams) ([]*dto.GetAllProductsResult, error) {
	res, err := r.q.GetAllProducts(ctx, r.mapper.ToGetAllProductsParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	results := r.mapper.ToGetAllProductsResult(res)
	if results == nil {
		return []*dto.GetAllProductsResult{}, nil
	}

	return results, nil
}

func (r *repository) GetProductById(ctx context.Context, params *dto.GetProductByIdParams) (*dto.GetProductByIdResult, error) {
	res, err := r.q.GetProductById(ctx, r.mapper.ToGetProductByIdParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, dbError
	}

	return r.mapper.ToGetProductByIdResult(res), nil
}

func (r *repository) GetProductBySlug(ctx context.Context, params *dto.GetProductBySlugParams) (*dto.GetProductBySlugResult, error) {
	res, err := r.q.GetProductBySlug(ctx, r.mapper.ToGetProductBySlugParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, dbError
	}

	return r.mapper.ToGetProductBySlugResult(res), nil
}

func (r *repository) GetProductsByIds(ctx context.Context, params *dto.GetProductsByIdsParams) ([]*dto.GetProductsByIdsResult, error) {
	res, err := r.q.GetProductsByIds(ctx, r.mapper.ToGetProductsByIdsParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	results := r.mapper.ToGetProductsByIdsResult(res)
	if results == nil {
		return []*dto.GetProductsByIdsResult{}, nil
	}

	return results, nil
}

func (r *repository) UpdateProduct(ctx context.Context, params *dto.UpdateProductParams) (*dto.UpdateProductResult, error) {
	res, err := r.q.UpdateProduct(ctx, r.mapper.ToUpdateProductParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		if errors.Is(dbError, db.ErrNotFound) {
			return nil, ErrProductNotFound
		}
		if errors.Is(dbError, db.ErrUniqueViolation) {
			return nil, ErrProductSlugAlreadyExists
		}
		return nil, dbError
	}

	return r.mapper.ToUpdateProductResult(res), nil
}

func (r *repository) CreateVirtualTryOn(ctx context.Context, params *dto.CreateVirtualTryOnParams) (*dto.CreateVirtualTryOnResult, error) {
	res, err := r.q.CreateVirtualTryOn(ctx, r.mapper.ToCreateVirtualTryOnParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	return r.mapper.ToCreateVirtualTryOn(res), nil
}

func (r *repository) SearchProducts(ctx context.Context, params *dto.SearchProductsParams) ([]*dto.SearchProductsResult, error) {
	res, err := r.q.SearchProducts(ctx, r.mapper.ToSearchProductsParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	results := r.mapper.ToSearchProductsResult(res)
	if results == nil {
		return []*dto.SearchProductsResult{}, nil
	}

	return results, nil
}

func (r *repository) CountSearchProducts(ctx context.Context, params *dto.CountSearchProductsParams) (int64, error) {
	res, err := r.q.CountSearchProducts(ctx, r.mapper.ToCountSearchProductsParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return 0, dbError
	}

	return res, nil
}

func (r *repository) AutocompleteProducts(ctx context.Context, params *dto.AutocompleteProductsParams) ([]*dto.AutocompleteProductsResult, error) {
	res, err := r.q.AutocompleteProducts(ctx, r.mapper.ToAutocompleteProductsParams(params))
	if dbError := db.HandleDBError(err); dbError != nil {
		return nil, dbError
	}

	results := r.mapper.ToAutocompleteProductsResult(res)
	if results == nil {
		return []*dto.AutocompleteProductsResult{}, nil
	}

	return results, nil
}
