package v1

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/Baocq711/be-dacn/product-service/generated/sqlc"
	categoryV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/category/v1"
	categoryDtoV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/category/v1/dto"
	"github.com/Baocq711/be-dacn/product-service/internal/domains/product/v1/dto"
	tagDtoV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/tag/v1/dto"
	variantV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/variant/v1"
	variantDtoV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/variant/v1/dto"
	"github.com/Baocq711/be-dacn/product-service/internal/platform/cache"
	"github.com/Baocq711/be-dacn/product-service/internal/platform/db"
	"github.com/Baocq711/be-dacn/product-service/pkg/utils"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	sharedDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	"github.com/google/uuid"
	"github.com/gosimple/slug"
	"golang.org/x/sync/errgroup"
)

type Service interface {
	CreateProduct(context.Context, *dto.CreateProductInput, metadata.RequestMetadata) (*dto.CreateProductResponse, error)
	GetAllProducts(context.Context, *dto.GetAllProductInput, metadata.RequestMetadata) (*dto.GetAllProductResponse, error)
	GetProductById(context.Context, *dto.GetProductByIdInput, metadata.RequestMetadata) (*dto.GetProductByIdResponse, error)
	GetProductBySlug(context.Context, *dto.GetProductBySlugInput, metadata.RequestMetadata) (*dto.GetProductBySlugResponse, error)
	UpdateProduct(context.Context, *dto.UpdateProductInput, metadata.RequestMetadata) (*dto.UpdateProductResponse, error)
	DeleteProduct(context.Context, *dto.DeleteProductInput, metadata.RequestMetadata) error
	GetProductsByIds(context.Context, *dto.GetProductsByIdsInput, metadata.RequestMetadata) (*dto.GetProductsByIdsResponse, error)
	VirtualTryOn(context.Context, *dto.VirtualTryOnInput, metadata.RequestMetadata) (*dto.VirtualTryOnResponse, error)
	SearchProducts(context.Context, *dto.SearchProductsInput, metadata.RequestMetadata) (*dto.SearchProductsResponse, error)
	AutocompleteProducts(context.Context, *dto.AutocompleteProductsInput, metadata.RequestMetadata) (*dto.AutocompleteProductsResponse, error)
}

type VariantRepository interface {
	CheckSkuExists(context.Context, *variantDtoV1.CheckSkuExistsParams) (bool, error)
	CheckSkuExistsExcludeId(context.Context, *variantDtoV1.CheckSkuExistsExcludeIdParams) (bool, error)
	CreateVariant(context.Context, *variantDtoV1.CreateVariantParams) (*variantDtoV1.CreateVariantResult, error)
	GetVariantById(context.Context, *variantDtoV1.GetVariantByIdParams) (*variantDtoV1.GetVariantByIdResult, error)
	ListVariantsByProductId(context.Context, *variantDtoV1.ListVariantsByProductIdParams) ([]*variantDtoV1.ListVariantsByProductIdResult, error)
	ListVariantsByProductIds(context.Context, *variantDtoV1.ListVariantsByProductIdsParams) ([]*variantDtoV1.ListVariantsByProductIdsResult, error)
	UpdateVariant(context.Context, *variantDtoV1.UpdateVariantParams) (*variantDtoV1.UpdateVariantResult, error)
	SoftDeleteMissingVariantsByIds(context.Context, *variantDtoV1.SoftDeleteMissingVariantsByIdsParams) (int64, error)
	DeleteVariantsByProductId(context.Context, *variantDtoV1.DeleteVariantsByProductIdParams) error
	CreateVariantsWithBatchOne(context.Context, []*variantDtoV1.CreateVariantsWithBatchOneParams) ([]*variantDtoV1.CreateVariantsWithBatchOneResult, error)
}

type TagRepository interface {
	ListTagsByProductId(context.Context, *tagDtoV1.ListTagsByProductIdParams) ([]*tagDtoV1.ListTagsByProductIdResult, error)
}

type CategoryRepository interface {
	CheckCategoryExistsById(context.Context, *categoryDtoV1.CheckCategoryExistsByIdParams) (bool, error)
	GetCategoryById(context.Context, *categoryDtoV1.GetCategoryByIdParams) (*categoryDtoV1.GetCategoryByIdResult, error)
	GetCategoryPathBySlug(context.Context, *categoryDtoV1.GetCategoryPathBySlugParams) (*categoryDtoV1.GetCategoryPathBySlugResult, error)
}

type TryOnClient interface {
	TryOn(ctx context.Context, req *TryOnRequest) (*TryOnResponse, error)
}

type TryOnRequest struct {
	PersonImageUrl     string
	ClothImageUrl      string
	GarmentDescription string
	IsChecked          bool
	IsCheckedCrop      bool
	DenoiseSteps       int64
	Seed               int64
}

type TryOnResponse struct {
	PersonImageUrl string
	ClothImageUrl  string
	ResultImageUrl string
	MaskImageUrl   string
	ProcessingTime float64
}

type ServiceDeps struct {
	Repository              Repository
	RepositoryMapper        dto.RepositoryMapper
	CategoryRepository      CategoryRepository
	VariantRepository       VariantRepository
	VariantRepositoryMapper variantDtoV1.RepositoryMapper
	TagRepository           TagRepository
	Cache                   *cache.ProductCache
	TryOnClient             TryOnClient

	Tx   db.TxManager
	Grpc *grpc.Error
}

type service struct {
	repository              Repository
	repositoryMapper        dto.RepositoryMapper
	categoryRepository      CategoryRepository
	variantRepository       VariantRepository
	variantRepositoryMapper variantDtoV1.RepositoryMapper
	tagRepository           TagRepository
	cache                   *cache.ProductCache
	tryOnClient             TryOnClient

	tx   db.TxManager
	grpc *grpc.Error
}

func NewService(deps ServiceDeps) Service {
	return &service{
		repository:              deps.Repository,
		repositoryMapper:        deps.RepositoryMapper,
		categoryRepository:      deps.CategoryRepository,
		variantRepository:       deps.VariantRepository,
		variantRepositoryMapper: deps.VariantRepositoryMapper,
		tagRepository:           deps.TagRepository,
		cache:                   deps.Cache,
		tryOnClient:             deps.TryOnClient,

		tx:   deps.Tx,
		grpc: deps.Grpc,
	}
}

func (s *service) CreateProduct(ctx context.Context, input *dto.CreateProductInput, md metadata.RequestMetadata) (*dto.CreateProductResponse, error) {
	if input.CategoryId != nil {
		exists, err := s.categoryRepository.CheckCategoryExistsById(ctx, &categoryDtoV1.CheckCategoryExistsByIdParams{
			CategoryId: *input.CategoryId,
		})
		if err != nil {
			if errors.Is(err, ErrProductNotFound) {
				return nil, s.grpc.NotFound("Sản phẩm không tồn tại")
			}
			if errors.Is(err, ErrProductSlugAlreadyExists) {
				return nil, s.grpc.AlreadyExists("Slug sản phẩm đã tồn tại")
			}
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra danh mục tồn tại")
		}
		if !exists {
			return nil, s.grpc.NotFound("Danh mục không tồn tại")
		}
	}

	productSlug := slug.Make(input.Name)

	var productResult *dto.CreateProductResult
	var variantsResult []*variantDtoV1.CreateVariantsWithBatchOneResult

	err := s.tx.ExecTx(ctx, func(q sqlc.Querier) error {
		productRepository := NewRepository(q, s.repositoryMapper)
		variantRepository := variantV1.NewRepository(q, s.variantRepositoryMapper)

		createProductParams := &dto.CreateProductParams{
			CategoryId:  input.CategoryId,
			Name:        input.Name,
			Slug:        productSlug,
			Description: input.Description,
			BasePrice:   input.BasePrice,
			Attributes:  input.Attributes,
			Images:      input.Images,
		}

		createProductResult, err := productRepository.CreateProduct(ctx, createProductParams)
		if err != nil {
			if !errors.Is(err, ErrProductSlugAlreadyExists) {
				if errors.Is(err, ErrProductNotFound) {
					return s.grpc.NotFound("Sản phẩm không tồn tại")
				}
				if errors.Is(err, ErrProductSlugAlreadyExists) {
					return s.grpc.AlreadyExists("Slug sản phẩm đã tồn tại")
				}
				return s.grpc.MapDBToGRPC(err, "Lỗi khi tạo sản phẩm")
			}

			uuidV7, _ := uuid.NewV7()
			createProductParams.Slug = strings.Join([]string{productSlug, uuidV7.String()[24:]}, "-i.")
			createProductResult, err = productRepository.CreateProduct(ctx, createProductParams)
			if err != nil {
				if errors.Is(err, ErrProductNotFound) {
					return s.grpc.NotFound("Sản phẩm không tồn tại")
				}
				if errors.Is(err, ErrProductSlugAlreadyExists) {
					return s.grpc.AlreadyExists("Slug sản phẩm đã tồn tại")
				}
				return s.grpc.MapDBToGRPC(err, "Lỗi khi tạo sản phẩm sau khi đổi slug")
			}
		}

		productResult = createProductResult

		createVariantsWithBatchOneParams := make([]*variantDtoV1.CreateVariantsWithBatchOneParams, 0, len(input.Variants))
		for _, v := range input.Variants {
			createVariantsWithBatchOneParams = append(createVariantsWithBatchOneParams, &variantDtoV1.CreateVariantsWithBatchOneParams{
				ProductId:  createProductResult.ProductId,
				Sku:        utils.NormalizeSku(v.Sku),
				Name:       v.Name,
				Price:      v.Price,
				Images:     v.Images,
				Attributes: v.Attributes,
			})
		}

		if len(createVariantsWithBatchOneParams) > 0 {
			createVariantsWithBatchResult, err := variantRepository.CreateVariantsWithBatchOne(ctx, createVariantsWithBatchOneParams)
			if err != nil {
				if errors.Is(err, variantV1.ErrVariantSkuAlreadyExists) {
					return s.grpc.AlreadyExists("Sku biến thể bị trùng")
				}
				if errors.Is(err, ErrProductNotFound) {
					return s.grpc.NotFound("Sản phẩm không tồn tại")
				}
				if errors.Is(err, ErrProductSlugAlreadyExists) {
					return s.grpc.AlreadyExists("Slug sản phẩm đã tồn tại")
				}
				return s.grpc.MapDBToGRPC(err, "Lỗi khi tạo biến thể hàng loạt")
			}

			variantsResult = createVariantsWithBatchResult
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	if s.cache != nil {
		_ = s.cache.InvalidateAllLists(ctx)
	}

	variants := make([]*variantDtoV1.Variant, len(variantsResult))
	for i, v := range variantsResult {
		variants[i] = &variantDtoV1.Variant{
			VariantId:  v.VariantId,
			ProductId:  v.ProductId,
			Sku:        v.Sku,
			Name:       v.Name,
			Price:      v.Price,
			Images:     v.Images,
			Attributes: v.Attributes,
			CreatedAt:  v.CreatedAt,
			UpdatedAt:  v.UpdatedAt,
		}
	}

	return &dto.CreateProductResponse{
		Product: &dto.Product{
			ProductId:   productResult.ProductId,
			Name:        productResult.Name,
			Slug:        productResult.Slug,
			Description: productResult.Description,
			BasePrice:   productResult.BasePrice,
			Attributes:  productResult.Attributes,
			Images:      productResult.Images,
			IsActive:    productResult.IsActive,
			CategoryId:  productResult.CategoryId,
			CreatedAt:   productResult.CreatedAt,
			UpdatedAt:   productResult.UpdatedAt,
		},
		Variants: variants,
	}, nil
}

func (s *service) GetAllProducts(ctx context.Context, input *dto.GetAllProductInput, md metadata.RequestMetadata) (*dto.GetAllProductResponse, error) {
	if input.PaginationRequest == nil {
		input.PaginationRequest = &sharedDto.PaginationRequest{}
	}
	if input.Page == nil {
		input.Page = new(int64)
		*input.Page = 1
	}
	if input.Limit == nil {
		input.Limit = new(int64)
		*input.Limit = 10
	}
	page := max(1, *input.Page)
	limit := max(1, *input.Limit)
	offset := (page - 1) * limit

	var categoryPath *string
	if input.CategorySlug != nil {
		categoryPathResult, err := s.categoryRepository.GetCategoryPathBySlug(ctx, &categoryDtoV1.GetCategoryPathBySlugParams{Slug: *input.CategorySlug})
		if err != nil {
			if errors.Is(err, categoryV1.ErrCategoryNotFound) {
				return nil, s.grpc.NotFound("Danh mục không tồn tại")
			}
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy đường dẫn danh mục")
		}
		categoryPath = &categoryPathResult.Path
	}

	var categoryId *uuid.UUID
	if input.CategoryId != nil && categoryPath == nil {
		categoryId = input.CategoryId
	}

	var order *string
	if input.Order != nil {
		o := strings.ToLower(input.Order.String())
		order = &o
	}

	// Try cache
	var cacheKey string
	if s.cache != nil {
		cacheKey = cache.BuildListCacheKey(map[string]any{
			"search": input.Search, "catId": categoryId, "catPath": categoryPath,
			"orderBy": input.OrderBy, "order": order, "offset": offset, "limit": limit,
		})
		if cached, err := s.cache.GetProductList(ctx, cacheKey); err == nil {
			var resp dto.GetAllProductResponse
			if json.Unmarshal(cached, &resp) == nil {
				return &resp, nil
			}
		}
	}

	type productsResult struct {
		products []*dto.GetAllProductsResult
		err      error
	}
	type countResult struct {
		count int64
		err   error
	}

	productsChan := make(chan productsResult, 1)
	countChan := make(chan countResult, 1)

	go func() {
		products, err := s.repository.GetAllProducts(ctx, &dto.GetAllProductsParams{
			Search:       input.Search,
			CategoryId:   categoryId,
			CategoryPath: categoryPath,
			OrderBy:      input.OrderBy,
			Order:        order,
			Offset:       offset,
			Limit:        limit,
		})
		productsChan <- productsResult{products: products, err: err}
	}()

	go func() {
		count, err := s.repository.CountProducts(ctx, &dto.CountProductsParams{
			Search:       input.Search,
			CategoryId:   categoryId,
			CategoryPath: categoryPath,
		})
		countChan <- countResult{count: count, err: err}
	}()

	pResult := <-productsChan
	cResult := <-countChan

	if pResult.err != nil {
		return nil, s.grpc.MapDBToGRPC(pResult.err, "Lỗi khi lấy danh sách sản phẩm")
	}
	if cResult.err != nil {
		return nil, s.grpc.MapDBToGRPC(cResult.err, "Lỗi khi đếm sản phẩm")
	}

	products := make([]*dto.Product, len(pResult.products))
	for i, p := range pResult.products {
		products[i] = &dto.Product{
			ProductId: p.ProductId,
			Name:      p.Name,
			Slug:      p.Slug,
			BasePrice: p.BasePrice,
			Images:    p.Images,
			IsActive:  p.IsActive,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		}
	}

	totalPages := (cResult.count + limit - 1) / limit

	resp := &dto.GetAllProductResponse{
		Products: products,
		PaginationResponse: &sharedDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  cResult.count,
			TotalPages:  totalPages,
		},
	}

	// Set cache
	if s.cache != nil && cacheKey != "" {
		if data, err := json.Marshal(resp); err == nil {
			_ = s.cache.SetProductList(ctx, cacheKey, data)
		}
	}

	return resp, nil
}

func (s *service) GetProductById(ctx context.Context, input *dto.GetProductByIdInput, md metadata.RequestMetadata) (*dto.GetProductByIdResponse, error) {
	// Try cache
	if s.cache != nil {
		if cached, err := s.cache.GetProductById(ctx, input.ProductId.String()); err == nil {
			var resp dto.GetProductByIdResponse
			if json.Unmarshal(cached, &resp) == nil {
				return &resp, nil
			}
		}
	}

	result, err := s.repository.GetProductById(ctx, &dto.GetProductByIdParams{ProductId: input.ProductId})
	if err != nil {
		if errors.Is(err, ErrProductNotFound) {
			return nil, s.grpc.NotFound("Sản phẩm không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy sản phẩm theo Id")
	}

	product := &dto.Product{
		ProductId:   result.ProductId,
		Name:        result.Name,
		Slug:        result.Slug,
		Description: result.Description,
		BasePrice:   result.BasePrice,
		Attributes:  result.Attributes,
		Images:      result.Images,
		IsActive:    result.IsActive,
		CategoryId:  result.CategoryId,
		CreatedAt:   result.CreatedAt,
		UpdatedAt:   result.UpdatedAt,
	}

	g, gCtx := errgroup.WithContext(ctx)

	var (
		variantsResult []*variantDtoV1.ListVariantsByProductIdResult
		categoryResult *categoryDtoV1.GetCategoryByIdResult
		tagsResult     []*tagDtoV1.ListTagsByProductIdResult
	)

	g.Go(func() error {
		res, err := s.variantRepository.ListVariantsByProductId(gCtx, &variantDtoV1.ListVariantsByProductIdParams{
			ProductId: product.ProductId,
			Offset:    0,
			Limit:     1000,
		})
		if err != nil {
			return s.grpc.MapDBToGRPC(err, "Lỗi khi lấy biến thể sản phẩm")
		}
		variantsResult = res
		return nil
	})
	g.Go(func() error {
		if product.CategoryId == nil {
			return nil
		}
		res, err := s.categoryRepository.GetCategoryById(gCtx, &categoryDtoV1.GetCategoryByIdParams{CategoryId: *product.CategoryId})
		if err != nil {
			if errors.Is(err, categoryV1.ErrCategoryNotFound) {
				return s.grpc.WithLoggerMessage("Danh mục không tồn tại nhưng sản phẩm vẫn tham chiếu").AsWarn().NotFound("Danh mục không tồn tại")
			}
			return s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh mục sản phẩm")
		}
		categoryResult = res
		return nil
	})
	g.Go(func() error {
		res, err := s.tagRepository.ListTagsByProductId(gCtx, &tagDtoV1.ListTagsByProductIdParams{ProductId: product.ProductId})
		if err != nil {
			return s.grpc.MapDBToGRPC(err, "Lỗi khi lấy tags sản phẩm")
		}
		tagsResult = res
		return nil
	})
	if err := g.Wait(); err != nil {
		return nil, err
	}

	variants := make([]*variantDtoV1.Variant, len(variantsResult))
	for i, v := range variantsResult {
		variants[i] = &variantDtoV1.Variant{
			VariantId:  v.VariantId,
			ProductId:  v.ProductId,
			Sku:        v.Sku,
			Name:       v.Name,
			Price:      v.Price,
			Images:     v.Images,
			Attributes: v.Attributes,
			CreatedAt:  v.CreatedAt,
			UpdatedAt:  v.UpdatedAt,
		}
	}
	var category *categoryDtoV1.Category
	if categoryResult != nil {
		category = &categoryDtoV1.Category{
			CategoryId: categoryResult.CategoryId,
			Name:       categoryResult.Name,
			Slug:       categoryResult.Slug,
			Path:       categoryResult.Path,
			Level:      categoryResult.Level,
			CreatedAt:  &categoryResult.CreatedAt,
			UpdatedAt:  &categoryResult.UpdatedAt,
		}
	}
	tags := make([]*tagDtoV1.Tag, len(tagsResult))
	for i, t := range tagsResult {
		tags[i] = &tagDtoV1.Tag{
			TagId:       t.TagId,
			Name:        t.Name,
			Slug:        t.Slug,
			Description: t.Description,
			Icon:        t.Icon,
			Color:       t.Color,
			IsActive:    t.IsActive,
			CreatedAt:   t.CreatedAt,
			UpdatedAt:   t.UpdatedAt,
		}
	}

	resp := &dto.GetProductByIdResponse{
		Product:  product,
		Variants: variants,
		Category: category,
		Tags:     tags,
	}

	// Set cache
	if s.cache != nil {
		if data, err := json.Marshal(resp); err == nil {
			_ = s.cache.SetProductById(ctx, input.ProductId.String(), data)
		}
	}

	return resp, nil
}

func (s *service) GetProductBySlug(ctx context.Context, input *dto.GetProductBySlugInput, md metadata.RequestMetadata) (*dto.GetProductBySlugResponse, error) {
	// Try cache
	if s.cache != nil {
		if cached, err := s.cache.GetProductBySlug(ctx, input.Slug); err == nil {
			var resp dto.GetProductBySlugResponse
			if json.Unmarshal(cached, &resp) == nil {
				return &resp, nil
			}
		}
	}

	result, err := s.repository.GetProductBySlug(ctx, &dto.GetProductBySlugParams{Slug: input.Slug})
	if err != nil {
		if errors.Is(err, ErrProductNotFound) {
			return nil, s.grpc.NotFound("Sản phẩm không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, fmt.Sprintf("Lỗi khi lấy sản phẩm theo slug=%s", input.Slug))
	}

	product := &dto.Product{
		ProductId:   result.ProductId,
		Name:        result.Name,
		Slug:        result.Slug,
		Description: result.Description,
		BasePrice:   result.BasePrice,
		Attributes:  result.Attributes,
		Images:      result.Images,
		IsActive:    result.IsActive,
		CategoryId:  result.CategoryId,
		CreatedAt:   result.CreatedAt,
		UpdatedAt:   result.UpdatedAt,
	}

	g, gCtx := errgroup.WithContext(ctx)

	var (
		variantsResult []*variantDtoV1.ListVariantsByProductIdResult
		categoryResult *categoryDtoV1.GetCategoryByIdResult
		tagsResult     []*tagDtoV1.ListTagsByProductIdResult
	)

	g.Go(func() error {
		res, err := s.variantRepository.ListVariantsByProductId(gCtx, &variantDtoV1.ListVariantsByProductIdParams{
			ProductId: product.ProductId,
			Offset:    0,
			Limit:     1000,
		})
		if err != nil {
			return s.grpc.MapDBToGRPC(err, "Lỗi khi lấy biến thể sản phẩm")
		}
		variantsResult = res
		return nil
	})
	g.Go(func() error {
		if product.CategoryId == nil {
			return nil
		}
		res, err := s.categoryRepository.GetCategoryById(gCtx, &categoryDtoV1.GetCategoryByIdParams{CategoryId: *product.CategoryId})
		if err != nil {
			if errors.Is(err, categoryV1.ErrCategoryNotFound) {
				return s.grpc.WithLoggerMessage("Danh mục không tồn tại nhưng sản phẩm vẫn tham chiếu").AsWarn().NotFound("Danh mục không tồn tại")
			}
			return s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh mục sản phẩm")
		}
		categoryResult = res
		return nil
	})
	g.Go(func() error {
		res, err := s.tagRepository.ListTagsByProductId(gCtx, &tagDtoV1.ListTagsByProductIdParams{ProductId: product.ProductId})
		if err != nil {
			return s.grpc.MapDBToGRPC(err, "Lỗi khi lấy tags sản phẩm")
		}
		tagsResult = res
		return nil
	})
	if err := g.Wait(); err != nil {
		return nil, err
	}

	variants := make([]*variantDtoV1.Variant, len(variantsResult))
	for i, v := range variantsResult {
		variants[i] = &variantDtoV1.Variant{
			VariantId:  v.VariantId,
			ProductId:  v.ProductId,
			Sku:        v.Sku,
			Name:       v.Name,
			Price:      v.Price,
			Images:     v.Images,
			Attributes: v.Attributes,
			CreatedAt:  v.CreatedAt,
			UpdatedAt:  v.UpdatedAt,
		}
	}
	var category *categoryDtoV1.Category
	if categoryResult != nil {
		category = &categoryDtoV1.Category{
			CategoryId: categoryResult.CategoryId,
			Name:       categoryResult.Name,
			Slug:       categoryResult.Slug,
			Path:       categoryResult.Path,
			Level:      categoryResult.Level,
			CreatedAt:  &categoryResult.CreatedAt,
			UpdatedAt:  &categoryResult.UpdatedAt,
		}
	}
	tags := make([]*tagDtoV1.Tag, len(tagsResult))
	for i, t := range tagsResult {
		tags[i] = &tagDtoV1.Tag{
			TagId:       t.TagId,
			Name:        t.Name,
			Slug:        t.Slug,
			Description: t.Description,
			Icon:        t.Icon,
			Color:       t.Color,
			IsActive:    t.IsActive,
			CreatedAt:   t.CreatedAt,
			UpdatedAt:   t.UpdatedAt,
		}
	}

	resp := &dto.GetProductBySlugResponse{
		Product:  product,
		Variants: variants,
		Category: category,
		Tags:     tags,
	}

	// Set cache
	if s.cache != nil {
		if data, err := json.Marshal(resp); err == nil {
			_ = s.cache.SetProductBySlug(ctx, input.Slug, data)
		}
	}

	return resp, nil
}

func (s *service) UpdateProduct(ctx context.Context, input *dto.UpdateProductInput, md metadata.RequestMetadata) (*dto.UpdateProductResponse, error) {
	existing, err := s.repository.GetProductById(ctx, &dto.GetProductByIdParams{ProductId: input.ProductId})
	if err != nil {
		if errors.Is(err, ErrProductNotFound) {
			return nil, s.grpc.NotFound("Sản phẩm không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy sản phẩm để cập nhật")
	}

	if input.CategoryId != nil {
		exists, err := s.categoryRepository.CheckCategoryExistsById(ctx, &categoryDtoV1.CheckCategoryExistsByIdParams{
			CategoryId: *input.CategoryId,
		})
		if err != nil {
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra danh mục tồn tại")
		}
		if !exists {
			return nil, s.grpc.NotFound("Danh mục không tồn tại")
		}
	}

	var updateProductResult *dto.UpdateProductResult
	err = s.tx.ExecTx(ctx, func(q sqlc.Querier) error {
		productRepository := NewRepository(q, s.repositoryMapper)
		variantRepository := variantV1.NewRepository(q, s.variantRepositoryMapper)

		var err error
		updateProductResult, err = productRepository.UpdateProduct(ctx, &dto.UpdateProductParams{
			ProductId:   existing.ProductId,
			Name:        input.Name,
			Description: input.Description,
			BasePrice:   input.BasePrice,
			Attributes:  input.Attributes,
			Images:      input.Images,
			CategoryId:  input.CategoryId,
			IsActive:    input.IsActive,
		})
		if err != nil {
			return s.grpc.MapDBToGRPC(err, "Lỗi cập nhật sản phẩm")
		}

		if input.Variants != nil {
			keepVariantIds := make([]uuid.UUID, 0, len(input.Variants))

			for _, v := range input.Variants {
				sku := utils.NormalizeSku(v.Sku)

				if v.VariantId != nil {
					variant, err := variantRepository.GetVariantById(ctx, &variantDtoV1.GetVariantByIdParams{
						VariantId: *v.VariantId,
					})
					if err != nil {
						if errors.Is(err, variantV1.ErrVariantNotFound) {
							return s.grpc.NotFound("Biến thể không tồn tại")
						}
						return s.grpc.MapDBToGRPC(err, "Lỗi khi lấy biến thể để cập nhật")
					}
					if variant.ProductId != existing.ProductId {
						return s.grpc.InvalidArgument("Biến thể không thuộc sản phẩm")
					}

					skuExists, err := variantRepository.CheckSkuExistsExcludeId(ctx, &variantDtoV1.CheckSkuExistsExcludeIdParams{
						Sku:              sku,
						ExcludeVariantId: *v.VariantId,
					})
					if err != nil {
						return s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra Sku tồn tại")
					}
					if skuExists {
						return s.grpc.AlreadyExists("Sku biến thể bị trùng")
					}

					_, err = variantRepository.UpdateVariant(ctx, &variantDtoV1.UpdateVariantParams{
						VariantId:  *v.VariantId,
						Sku:        &sku,
						Name:       &v.Name,
						Price:      &v.Price,
						Images:     v.Images,
						Attributes: v.Attributes,
					})
					if err != nil {
						if errors.Is(err, variantV1.ErrVariantSkuAlreadyExists) {
							return s.grpc.AlreadyExists("Sku biến thể bị trùng")
						}
						return s.grpc.MapDBToGRPC(err, "Lỗi cập nhật biến thể")
					}
					keepVariantIds = append(keepVariantIds, *v.VariantId)
					continue
				}

				skuExists, err := variantRepository.CheckSkuExists(ctx, &variantDtoV1.CheckSkuExistsParams{Sku: sku})
				if err != nil {
					return s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra Sku tồn tại")
				}
				if skuExists {
					return s.grpc.AlreadyExists("Sku biến thể bị trùng")
				}

				createdVariant, err := variantRepository.CreateVariant(ctx, &variantDtoV1.CreateVariantParams{
					ProductId:  existing.ProductId,
					Sku:        sku,
					Name:       v.Name,
					Price:      v.Price,
					Images:     v.Images,
					Attributes: v.Attributes,
				})
				if err != nil {
					if errors.Is(err, variantV1.ErrVariantSkuAlreadyExists) {
						return s.grpc.AlreadyExists("Sku biến thể bị trùng")
					}
					return s.grpc.MapDBToGRPC(err, "Lỗi tạo biến thể")
				}
				keepVariantIds = append(keepVariantIds, createdVariant.VariantId)
			}

			_, err = variantRepository.SoftDeleteMissingVariantsByIds(ctx, &variantDtoV1.SoftDeleteMissingVariantsByIdsParams{
				ProductId:      existing.ProductId,
				KeepVariantIds: keepVariantIds,
			})
			if err != nil {
				return s.grpc.MapDBToGRPC(err, "Lỗi xóa mềm biến thể bị thiếu")
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	// Invalidate caches for this product
	if s.cache != nil {
		_ = s.cache.InvalidateProduct(ctx, existing.ProductId.String(), existing.Slug)
	}

	product := &dto.Product{
		ProductId:   updateProductResult.ProductId,
		Name:        updateProductResult.Name,
		Slug:        updateProductResult.Slug,
		Description: updateProductResult.Description,
		BasePrice:   updateProductResult.BasePrice,
		Attributes:  updateProductResult.Attributes,
		Images:      updateProductResult.Images,
		IsActive:    updateProductResult.IsActive,
		CategoryId:  updateProductResult.CategoryId,
		CreatedAt:   updateProductResult.CreatedAt,
		UpdatedAt:   updateProductResult.UpdatedAt,
	}

	g, gCtx := errgroup.WithContext(ctx)

	var (
		variantsResult []*variantDtoV1.ListVariantsByProductIdResult
		categoryResult *categoryDtoV1.GetCategoryByIdResult
		tagsResult     []*tagDtoV1.ListTagsByProductIdResult
	)

	g.Go(func() error {
		res, err := s.variantRepository.ListVariantsByProductId(gCtx, &variantDtoV1.ListVariantsByProductIdParams{
			ProductId: product.ProductId,
			Offset:    0,
			Limit:     1000,
		})
		if err != nil {
			return s.grpc.MapDBToGRPC(err, "Lỗi khi lấy biến thể sản phẩm")
		}
		variantsResult = res
		return nil
	})
	g.Go(func() error {
		if product.CategoryId == nil {
			return nil
		}
		res, err := s.categoryRepository.GetCategoryById(gCtx, &categoryDtoV1.GetCategoryByIdParams{CategoryId: *product.CategoryId})
		if err != nil {
			if errors.Is(err, categoryV1.ErrCategoryNotFound) {
				return s.grpc.WithLoggerMessage("Danh mục không tồn tại nhưng sản phẩm vẫn tham chiếu").AsWarn().NotFound("Danh mục không tồn tại")
			}
			return s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh mục sản phẩm")
		}
		categoryResult = res
		return nil
	})
	g.Go(func() error {
		res, err := s.tagRepository.ListTagsByProductId(gCtx, &tagDtoV1.ListTagsByProductIdParams{ProductId: product.ProductId})
		if err != nil {
			return s.grpc.MapDBToGRPC(err, "Lỗi khi lấy tags sản phẩm")
		}
		tagsResult = res
		return nil
	})
	if err := g.Wait(); err != nil {
		return nil, err
	}

	variants := make([]*variantDtoV1.Variant, len(variantsResult))
	for i, v := range variantsResult {
		variants[i] = &variantDtoV1.Variant{
			VariantId:  v.VariantId,
			ProductId:  v.ProductId,
			Sku:        v.Sku,
			Name:       v.Name,
			Price:      v.Price,
			Images:     v.Images,
			Attributes: v.Attributes,
			CreatedAt:  v.CreatedAt,
			UpdatedAt:  v.UpdatedAt,
		}
	}
	var category *categoryDtoV1.Category
	if categoryResult != nil {
		category = &categoryDtoV1.Category{
			CategoryId: categoryResult.CategoryId,
			Name:       categoryResult.Name,
			Slug:       categoryResult.Slug,
			Path:       categoryResult.Path,
			Level:      categoryResult.Level,
			CreatedAt:  &categoryResult.CreatedAt,
			UpdatedAt:  &categoryResult.UpdatedAt,
		}
	}
	tags := make([]*tagDtoV1.Tag, len(tagsResult))
	for i, t := range tagsResult {
		tags[i] = &tagDtoV1.Tag{
			TagId:       t.TagId,
			Name:        t.Name,
			Slug:        t.Slug,
			Description: t.Description,
			Icon:        t.Icon,
			Color:       t.Color,
			IsActive:    t.IsActive,
			CreatedAt:   t.CreatedAt,
			UpdatedAt:   t.UpdatedAt,
		}
	}
	return &dto.UpdateProductResponse{
		Product:  product,
		Variants: variants,
		Category: category,
		Tags:     tags,
	}, nil
}

func (s *service) DeleteProduct(ctx context.Context, input *dto.DeleteProductInput, md metadata.RequestMetadata) error {
	exists, err := s.repository.CheckProductExists(ctx, &dto.CheckProductExistsParams{ProductId: input.ProductId})
	if err != nil {
		return s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra sản phẩm tồn tại")
	}
	if !exists {
		return s.grpc.NotFound("Sản phẩm không tồn tại")
	}

	err = s.tx.ExecTx(ctx, func(q sqlc.Querier) error {
		productRepository := NewRepository(q, s.repositoryMapper)
		variantRepository := variantV1.NewRepository(q, s.variantRepositoryMapper)

		if err := variantRepository.DeleteVariantsByProductId(ctx, &variantDtoV1.DeleteVariantsByProductIdParams{
			ProductId: input.ProductId,
		}); err != nil {
			return err
		}

		return productRepository.DeleteProduct(ctx, &dto.DeleteProductParams{ProductId: input.ProductId})
	})
	if err != nil {
		return s.grpc.MapDBToGRPC(err, "Lỗi xóa sản phẩm")
	}

	// Invalidate caches
	if s.cache != nil {
		_ = s.cache.InvalidateProduct(ctx, input.ProductId.String(), "")
	}

	return nil
}

func (s *service) GetProductsByIds(ctx context.Context, input *dto.GetProductsByIdsInput, md metadata.RequestMetadata) (*dto.GetProductsByIdsResponse, error) {
	productsResults, err := s.repository.GetProductsByIds(ctx, &dto.GetProductsByIdsParams{ProductIds: input.ProductIds})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy danh sách sản phẩm")
	}

	variantsResults, err := s.variantRepository.ListVariantsByProductIds(ctx, &variantDtoV1.ListVariantsByProductIdsParams{ProductIds: input.ProductIds})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh sách biến thể sản phẩm")
	}

	groupedVariants := make(map[uuid.UUID][]*variantDtoV1.Variant)

	for _, v := range variantsResults {
		variant := &variantDtoV1.Variant{
			VariantId:  v.VariantId,
			ProductId:  v.ProductId,
			Sku:        v.Sku,
			Name:       v.Name,
			Price:      v.Price,
			Images:     v.Images,
			Attributes: v.Attributes,
			CreatedAt:  v.CreatedAt,
			UpdatedAt:  v.UpdatedAt,
		}
		groupedVariants[v.ProductId] = append(groupedVariants[v.ProductId], variant)
	}

	productsWithVariants := make([]*dto.GetProductsByIdsResponse_ProductWithVariants, len(productsResults))
	for i, r := range productsResults {
		productsWithVariants[i] = &dto.GetProductsByIdsResponse_ProductWithVariants{
			Product: &dto.Product{
				ProductId:   r.ProductId,
				Name:        r.Name,
				Slug:        r.Slug,
				Description: r.Description,
				BasePrice:   r.BasePrice,
				Attributes:  r.Attributes,
				Images:      r.Images,
				IsActive:    r.IsActive,
				CategoryId:  r.CategoryId,
				CreatedAt:   r.CreatedAt,
				UpdatedAt:   r.UpdatedAt,
			},
			Variants: groupedVariants[r.ProductId],
		}
	}

	return &dto.GetProductsByIdsResponse{
		Products: productsWithVariants,
	}, nil
}

func (s *service) SearchProducts(ctx context.Context, input *dto.SearchProductsInput, md metadata.RequestMetadata) (*dto.SearchProductsResponse, error) {
	if input.PaginationRequest == nil {
		input.PaginationRequest = &sharedDto.PaginationRequest{}
	}
	if input.Page == nil {
		input.Page = new(int64)
		*input.Page = 1
	}
	if input.Limit == nil {
		input.Limit = new(int64)
		*input.Limit = 10
	}
	page := max(1, *input.Page)
	limit := max(1, *input.Limit)
	offset := (page - 1) * limit

	var categoryPath *string
	if input.CategorySlug != nil {
		categoryPathResult, err := s.categoryRepository.GetCategoryPathBySlug(ctx, &categoryDtoV1.GetCategoryPathBySlugParams{Slug: *input.CategorySlug})
		if err != nil {
			if errors.Is(err, categoryV1.ErrCategoryNotFound) {
				return nil, s.grpc.NotFound("Danh mục không tồn tại")
			}
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy đường dẫn danh mục")
		}
		categoryPath = &categoryPathResult.Path
	}

	var categoryId *uuid.UUID
	if input.CategoryId != nil && categoryPath == nil {
		categoryId = input.CategoryId
	}

	var order *string
	if input.PaginationRequest.Order != nil {
		o := strings.ToLower(input.PaginationRequest.Order.String())
		order = &o
	}

	searchParams := &dto.SearchProductsParams{
		Search:       input.Search,
		CategoryId:   categoryId,
		CategoryPath: categoryPath,
		MinPrice:     input.MinPrice,
		MaxPrice:     input.MaxPrice,
		TagIds:       input.TagIds,
		InStockOnly:  input.InStockOnly,
		OnSaleOnly:   input.OnSaleOnly,
		MinRating:    input.MinRating,
		OrderBy:      input.OrderBy,
		Order:        order,
		Offset:       offset,
		Limit:        limit,
	}
	countParams := &dto.CountSearchProductsParams{
		Search:       input.Search,
		CategoryId:   categoryId,
		CategoryPath: categoryPath,
		MinPrice:     input.MinPrice,
		MaxPrice:     input.MaxPrice,
		TagIds:       input.TagIds,
		InStockOnly:  input.InStockOnly,
		OnSaleOnly:   input.OnSaleOnly,
		MinRating:    input.MinRating,
	}

	type productsResult struct {
		products []*dto.SearchProductsResult
		err      error
	}
	type countResult struct {
		count int64
		err   error
	}

	productsChan := make(chan productsResult, 1)
	countChan := make(chan countResult, 1)

	go func() {
		products, err := s.repository.SearchProducts(ctx, searchParams)
		productsChan <- productsResult{products: products, err: err}
	}()

	go func() {
		count, err := s.repository.CountSearchProducts(ctx, countParams)
		countChan <- countResult{count: count, err: err}
	}()

	pResult := <-productsChan
	cResult := <-countChan

	if pResult.err != nil {
		return nil, s.grpc.MapDBToGRPC(pResult.err, "Lỗi khi tìm kiếm sản phẩm")
	}
	if cResult.err != nil {
		return nil, s.grpc.MapDBToGRPC(cResult.err, "Lỗi khi đếm kết quả tìm kiếm")
	}

	products := make([]*dto.Product, len(pResult.products))
	for i, p := range pResult.products {
		products[i] = &dto.Product{
			ProductId: p.ProductId,
			Name:      p.Name,
			Slug:      p.Slug,
			BasePrice: p.BasePrice,
			Images:    p.Images,
			IsActive:  p.IsActive,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		}
	}

	totalPages := (cResult.count + limit - 1) / limit

	return &dto.SearchProductsResponse{
		Products: products,
		PaginationResponse: &sharedDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  cResult.count,
			TotalPages:  totalPages,
		},
	}, nil
}

func (s *service) AutocompleteProducts(ctx context.Context, input *dto.AutocompleteProductsInput, md metadata.RequestMetadata) (*dto.AutocompleteProductsResponse, error) {
	limit := int64(5)
	if input.Limit != nil && *input.Limit > 0 {
		limit = *input.Limit
	}

	cacheKey := ""
	if s.cache != nil {
		cacheKey = cache.BuildListCacheKey(map[string]any{
			"autocomplete": input.Prefix,
			"limit":        limit,
		})
		if cached, err := s.cache.GetProductList(ctx, cacheKey); err == nil {
			var resp dto.AutocompleteProductsResponse
			if json.Unmarshal(cached, &resp) == nil {
				return &resp, nil
			}
		}
	}

	results, err := s.repository.AutocompleteProducts(ctx, &dto.AutocompleteProductsParams{
		Prefix: input.Prefix,
		Limit:  limit,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi gợi ý sản phẩm")
	}

	suggestions := make([]*dto.AutocompleteProductsResponse_Suggestion, len(results))
	for i, r := range results {
		suggestions[i] = &dto.AutocompleteProductsResponse_Suggestion{
			ProductId: r.ProductId,
			Name:      r.Name,
			Slug:      r.Slug,
			BasePrice: r.BasePrice,
			Images:    r.Images,
		}
	}

	resp := &dto.AutocompleteProductsResponse{Suggestions: suggestions}

	if s.cache != nil && cacheKey != "" {
		if data, err := json.Marshal(resp); err == nil {
			_ = s.cache.SetProductList(ctx, cacheKey, data)
		}
	}

	return resp, nil
}

func (s *service) VirtualTryOn(ctx context.Context, input *dto.VirtualTryOnInput, md metadata.RequestMetadata) (*dto.VirtualTryOnResponse, error) {
	if s.tryOnClient == nil {
		return nil, s.grpc.Unavailable("virtual try-on service is not configured")
	}

	isChecked := true
	if input.IsChecked != nil {
		isChecked = *input.IsChecked
	}
	isCheckedCrop := false
	if input.IsCheckedCrop != nil {
		isCheckedCrop = *input.IsCheckedCrop
	}
	denoiseSteps := input.DenoiseSteps
	if denoiseSteps <= 0 {
		denoiseSteps = 30
	}
	seed := input.Seed
	if seed <= 0 {
		seed = 42
	}

	req := &TryOnRequest{
		PersonImageUrl:     input.PersonImageUrl,
		ClothImageUrl:      input.ClothImageUrl,
		GarmentDescription: input.GarmentDescription,
		IsChecked:          isChecked,
		IsCheckedCrop:      isCheckedCrop,
		DenoiseSteps:       denoiseSteps,
		Seed:               seed,
	}

	resp, err := s.tryOnClient.TryOn(ctx, req)
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi gọi dịch vụ virtual try-on")
	}

	if md.UserId == uuid.Nil {
		return nil, s.grpc.Unauthenticated("Bạn chưa đăng nhập")
	}

	record, err := s.repository.CreateVirtualTryOn(ctx, &dto.CreateVirtualTryOnParams{
		UserId:             md.UserId,
		PersonImageUrl:     resp.PersonImageUrl,
		ClothImageUrl:      resp.ClothImageUrl,
		ResultImageUrl:     resp.ResultImageUrl,
		MaskImageUrl:       resp.MaskImageUrl,
		GarmentDescription: input.GarmentDescription,
		IsChecked:          isChecked,
		IsCheckedCrop:      isCheckedCrop,
		DenoiseSteps:       denoiseSteps,
		Seed:               seed,
		ProcessingTime:     resp.ProcessingTime,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lưu kết quả virtual try-on")
	}

	return &dto.VirtualTryOnResponse{
		VirtualTryOnId: record.VirtualTryOnId,
		PersonImageUrl: record.PersonImageUrl,
		ClothImageUrl:  record.ClothImageUrl,
		ResultImageUrl: record.ResultImageUrl,
		MaskImageUrl:   record.MaskImageUrl,
		ProcessingTime: record.ProcessingTime,
		CreatedAt:      record.CreatedAt,
	}, nil
}
