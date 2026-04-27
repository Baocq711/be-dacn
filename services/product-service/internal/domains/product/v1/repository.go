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
}

type repository struct {
	q      sqlc.Querier
	mapper dto.RepositoryMapper
}

func NewRepository(q sqlc.Querier) Repository {
	return &repository{
		q:      q,
		mapper: &dto.RepositoryMapperImpl{},
	}
}

func (r *repository) CheckProductExists(ctx context.Context, params *dto.CheckProductExistsParams) (bool, error) {
	res, err := r.q.CheckProductExists(ctx, r.mapper.ToCheckProductExistsParams(params))
	return res, db.HandleDBError(err)
}

func (r *repository) CheckProductSlugExists(ctx context.Context, params *dto.CheckProductSlugExistsParams) (bool, error) {
	res, err := r.q.CheckProductSlugExists(ctx, r.mapper.ToCheckProductSlugExistsParams(params))
	return res, db.HandleDBError(err)
}

func (r *repository) CountProducts(ctx context.Context, params *dto.CountProductsParams) (int64, error) {
	res, err := r.q.CountProducts(ctx, r.mapper.ToCountProductsParams(params))
	return res, db.HandleDBError(err)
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
	err := r.q.DeleteProduct(ctx, r.mapper.ToDeleteProductParams(params))
	return db.HandleDBError(err)
}

func (r *repository) GetAllProducts(ctx context.Context, params *dto.GetAllProductsParams) ([]*dto.GetAllProductsResult, error) {
	res, err := r.q.GetAllProducts(ctx, r.mapper.ToGetAllProductsParams(params))
	return r.mapper.ToGetAllProductsResult(res), db.HandleDBError(err)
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
	return r.mapper.ToGetProductsByIdsResult(res), db.HandleDBError(err)
}

func (r *repository) UpdateProduct(ctx context.Context, params *dto.UpdateProductParams) (*dto.UpdateProductResult, error) {
	res, err := r.q.UpdateProduct(ctx, r.mapper.ToUpdateProductParams(params))
	return r.mapper.ToUpdateProductResult(res), db.HandleDBError(err)
}
