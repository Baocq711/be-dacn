package modules

import (
	"github.com/Baocq711/be-dacn/product-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/product-service/internal/clients/tryon"
	bulkDiscountV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/bulk_discount/v1"
	bulkDiscountDtoV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/bulk_discount/v1/dto"
	categoryV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/category/v1"
	categoryDtoV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/category/v1/dto"
	flashSaleV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/flash_sale/v1"
	flashSaleDtoV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/flash_sale/v1/dto"
	inventoryV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/inventory/v1"
	inventoryDtoV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/inventory/v1/dto"
	productV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/product/v1"
	productDtoV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/product/v1/dto"
	promotionV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/promotion/v1"
	promotionDtoV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/promotion/v1/dto"
	reviewV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/review/v1"
	reviewDtoV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/review/v1/dto"
	tagV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/tag/v1"
	tagDtoV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/tag/v1/dto"
	variantV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/variant/v1"
	variantDtoV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/variant/v1/dto"
	"github.com/Baocq711/be-dacn/product-service/internal/platform/cache"
	"github.com/Baocq711/be-dacn/product-service/internal/platform/db"
	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/cloudinary"
	grpcError "github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
)

type RegisterAllServicesDeps struct {
	Server       *grpc.Server
	Pool         *pgxpool.Pool
	Validation   *validation.Validation
	Cloudinary   *cloudinary.Client
	Redis        *redis.Client
	TryOnBaseUrl string
}

func RegisterAllServices(deps RegisterAllServicesDeps) {
	querier := sqlc.New(deps.Pool)
	txManager := db.NewRepository(db.RepositoryDeps{Pool: deps.Pool})
	grpc := grpcError.New().WithComponent("Service")

	// Phase 1: Create all repositories
	productRepository := productV1.NewRepository(querier, &productDtoV1.RepositoryMapperImpl{})
	categoryRepository := categoryV1.NewRepository(querier, &categoryDtoV1.RepositoryMapperImpl{})
	variantRepository := variantV1.NewRepository(querier, &variantDtoV1.RepositoryMapperImpl{})
	tagRepository := tagV1.NewRepository(querier, &tagDtoV1.RepositoryMapperImpl{})
	reviewRepository := reviewV1.NewRepository(querier, &reviewDtoV1.RepositoryMapperImpl{})
	promotionRepository := promotionV1.NewRepository(querier, &promotionDtoV1.RepositoryMapperImpl{})
	inventoryRepository := inventoryV1.NewRepository(querier, &inventoryDtoV1.RepositoryMapperImpl{})
	flashSaleRepository := flashSaleV1.NewRepository(querier, &flashSaleDtoV1.RepositoryMapperImpl{})
	bulkDiscountRepository := bulkDiscountV1.NewRepository(querier, &bulkDiscountDtoV1.RepositoryMapperImpl{})

	// Create cache layers
	var productCache *cache.ProductCache
	var categoryCache *cache.CategoryCache
	if deps.Redis != nil {
		productCache = cache.NewProductCache(deps.Redis)
		categoryCache = cache.NewCategoryCache(deps.Redis)
	}

	// Create optional tryon client
	var tryOnClient productV1.TryOnClient
	if deps.TryOnBaseUrl != "" {
		tryOnRawClient := tryon.NewClient(deps.TryOnBaseUrl, deps.Cloudinary)
		tryOnClient = productV1.NewTryOnAdapter(tryOnRawClient)
	}

	// Phase 2: Init modules with cross-domain repos
	productModule := InitProductModule(ProductModuleDeps{
		ProductRepository:  productRepository,
		CategoryRepository: categoryRepository,
		VariantRepository:  variantRepository,
		TagRepository:      tagRepository,
		Cache:              productCache,
		TryOnClient:        tryOnClient,
		Tx:                 txManager,
		Grpc:               grpc,
		Validation:         deps.Validation,
	})

	categoryModule := InitCategoryModule(CategoryModuleDeps{
		CategoryRepository: categoryRepository,
		Cache:              categoryCache,
		Tx:                 txManager,
		Grpc:               grpc,
		Validation:         deps.Validation,
	})

	tagModule := InitTagModule(TagModuleDeps{
		TagRepository:     tagRepository,
		ProductRepository: productRepository,
		Grpc:              grpc,
		Validation:        deps.Validation,
	})

	variantModule := InitVariantModule(VariantModuleDeps{
		VariantRepository: variantRepository,
		ProductRepository: productRepository,
		Grpc:              grpc,
		Validation:        deps.Validation,
	})

	reviewModule := InitReviewModule(ReviewModuleDeps{
		ReviewRepository:  reviewRepository,
		ProductRepository: productRepository,
		Grpc:              grpc,
		Validation:        deps.Validation,
	})

	promotionModule := InitPromotionModule(PromotionModuleDeps{
		PromotionRepository: promotionRepository,
		Tx:                  txManager,
		Grpc:                grpc,
		Validation:          deps.Validation,
	})

	inventoryModule := InitInventoryModule(InventoryModuleDeps{
		InventoryRepository:       inventoryRepository,
		InventoryRepositoryMapper: &inventoryDtoV1.RepositoryMapperImpl{},
		Tx:                        txManager,
		Grpc:                      grpc,
		Validation:                deps.Validation,
	})

	flashSaleModule := InitFlashSaleModule(FlashSaleModuleDeps{
		FlashSaleRepository: flashSaleRepository,
		Tx:                  txManager,
		Grpc:                grpc,
		Validation:          deps.Validation,
	})

	bulkDiscountModule := InitBulkDiscountModule(BulkDiscountModuleDeps{
		Repository: bulkDiscountRepository,
		Grpc:       grpc,
		Validation: deps.Validation,
	})

	imageHandler := InitImageModule(ImageModuleDeps{
		Cloudinary: deps.Cloudinary,
		Grpc:       grpc,
		Validation: deps.Validation,
	})

	productv1.RegisterProductServiceServer(deps.Server, productModule.PublicHandler)
	productv1.RegisterProductManagementServiceServer(deps.Server, productModule.ManagementHandler)
	productv1.RegisterProductInternalServiceServer(deps.Server, productModule.InternalHandler)
	productv1.RegisterCategoryServiceServer(deps.Server, categoryModule.PublicHandler)
	productv1.RegisterCategoryManagementServiceServer(deps.Server, categoryModule.ManagementHandler)
	productv1.RegisterTagServiceServer(deps.Server, tagModule.PublicHandler)
	productv1.RegisterTagManagementServiceServer(deps.Server, tagModule.ManagementHandler)
	productv1.RegisterVariantServiceServer(deps.Server, variantModule.PublicHandler)
	productv1.RegisterVariantManagementServiceServer(deps.Server, variantModule.ManagementHandler)
	productv1.RegisterVariantInternalServiceServer(deps.Server, variantModule.InternalHandler)
	productv1.RegisterReviewServiceServer(deps.Server, reviewModule.PublicHandler)
	productv1.RegisterReviewManagementServiceServer(deps.Server, reviewModule.ManagementHandler)
	productv1.RegisterPromotionServiceServer(deps.Server, promotionModule.PublicHandler)
	productv1.RegisterPromotionInternalServiceServer(deps.Server, promotionModule.InternalHandler)
	productv1.RegisterPromotionManagementServiceServer(deps.Server, promotionModule.ManagementHandler)
	productv1.RegisterInventoryServiceServer(deps.Server, inventoryModule.PublicHandler)
	productv1.RegisterInventoryInternalServiceServer(deps.Server, inventoryModule.InternalHandler)
	productv1.RegisterInventoryManagementServiceServer(deps.Server, inventoryModule.ManagementHandler)
	productv1.RegisterImageServiceServer(deps.Server, imageHandler)
	productv1.RegisterFlashSaleServiceServer(deps.Server, flashSaleModule.PublicHandler)
	productv1.RegisterFlashSaleInternalServiceServer(deps.Server, flashSaleModule.InternalHandler)
	productv1.RegisterFlashSaleManagementServiceServer(deps.Server, flashSaleModule.ManagementHandler)
	productv1.RegisterBulkDiscountServiceServer(deps.Server, bulkDiscountModule.PublicHandler)
	productv1.RegisterBulkDiscountInternalServiceServer(deps.Server, bulkDiscountModule.InternalHandler)
	productv1.RegisterBulkDiscountManagementServiceServer(deps.Server, bulkDiscountModule.ManagementHandler)
}
