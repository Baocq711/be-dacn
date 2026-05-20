package modules

import (
	"time"

	bulkDiscountV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/bulk_discount/v1"
	categoryV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/category/v1"
	flashSaleV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/flash_sale/v1"
	imageV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/image/v1"

	inventoryV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/inventory/v1"
	productV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/product/v1"
	promotionV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/promotion/v1"
	reviewV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/review/v1"
	tagV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/tag/v1"
	variantV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/variant/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"google.golang.org/grpc"
)

type ProductModuleDeps struct {
	Address    string
	Logger     *logger.Logger
	Validation *validation.Validation
}

type CategoryModuleDeps = ProductModuleDeps
type VariantModuleDeps = ProductModuleDeps
type TagModuleDeps = ProductModuleDeps
type ReviewModuleDeps = ProductModuleDeps
type ImageModuleDeps = ProductModuleDeps

type InventoryModuleDeps = ProductModuleDeps
type PromotionModuleDeps = ProductModuleDeps
type FlashSaleModuleDeps = ProductModuleDeps
type BulkDiscountModuleDeps = ProductModuleDeps

const (
	defaultClientTimeout      = 30 * time.Second
	uploadImagesClientTimeout = 200 * time.Second
	defaultClientTimeWait     = 200 * time.Second
)

func productTimeoutConfig() productV1.ClientTimeoutConfig {
	return productV1.ClientTimeoutConfig{
		ListProducts:         defaultClientTimeout,
		CreateProduct:        defaultClientTimeout,
		GetProductById:       defaultClientTimeout,
		GetProductBySlug:     defaultClientTimeout,
		UpdateProduct:        defaultClientTimeout,
		DeleteProduct:        defaultClientTimeout,
		VirtualTryOn:         5 * time.Minute,
		SearchProducts:       defaultClientTimeout,
		AutocompleteProducts: defaultClientTimeout,
	}
}

func productTimeWaitConfig() productV1.ClientTimeWaitConfig {
	return productV1.ClientTimeWaitConfig{
		ListProducts:         defaultClientTimeWait,
		CreateProduct:        defaultClientTimeWait,
		GetProductById:       defaultClientTimeWait,
		GetProductBySlug:     defaultClientTimeWait,
		UpdateProduct:        defaultClientTimeWait,
		DeleteProduct:        defaultClientTimeWait,
		VirtualTryOn:         defaultClientTimeWait,
		SearchProducts:       defaultClientTimeWait,
		AutocompleteProducts: defaultClientTimeWait,
	}
}

func categoryTimeoutConfig() categoryV1.ClientTimeoutConfig {
	return categoryV1.ClientTimeoutConfig{
		ListCategories:    defaultClientTimeout,
		CreateCategory:    defaultClientTimeout,
		GetCategoryById:   defaultClientTimeout,
		GetCategoryBySlug: defaultClientTimeout,
		UpdateCategory:    defaultClientTimeout,
		DeleteCategory:    defaultClientTimeout,
	}
}

func categoryTimeWaitConfig() categoryV1.ClientTimeWaitConfig {
	return categoryV1.ClientTimeWaitConfig{
		ListCategories:    defaultClientTimeWait,
		CreateCategory:    defaultClientTimeWait,
		GetCategoryById:   defaultClientTimeWait,
		GetCategoryBySlug: defaultClientTimeWait,
		UpdateCategory:    defaultClientTimeWait,
		DeleteCategory:    defaultClientTimeWait,
	}
}

func variantTimeoutConfig() variantV1.ClientTimeoutConfig {
	return variantV1.ClientTimeoutConfig{
		ListVariantsByProductId: defaultClientTimeout,
		CreateVariant:           defaultClientTimeout,
		GetVariantById:          defaultClientTimeout,
		GetVariantBySku:         defaultClientTimeout,
		UpdateVariant:           defaultClientTimeout,
		DeleteVariant:           defaultClientTimeout,
	}
}

func variantTimeWaitConfig() variantV1.ClientTimeWaitConfig {
	return variantV1.ClientTimeWaitConfig{
		ListVariantsByProductId: defaultClientTimeWait,
		CreateVariant:           defaultClientTimeWait,
		GetVariantById:          defaultClientTimeWait,
		GetVariantBySku:         defaultClientTimeWait,
		UpdateVariant:           defaultClientTimeWait,
		DeleteVariant:           defaultClientTimeWait,
	}
}

func tagTimeoutConfig() tagV1.ClientTimeoutConfig {
	return tagV1.ClientTimeoutConfig{
		ListTags:            defaultClientTimeout,
		CreateTag:           defaultClientTimeout,
		GetTagById:          defaultClientTimeout,
		GetTagBySlug:        defaultClientTimeout,
		UpdateTag:           defaultClientTimeout,
		DeleteTag:           defaultClientTimeout,
		ListTagsByProductId: defaultClientTimeout,
		AddProductTag:       defaultClientTimeout,
		RemoveProductTag:    defaultClientTimeout,
	}
}

func tagTimeWaitConfig() tagV1.ClientTimeWaitConfig {
	return tagV1.ClientTimeWaitConfig{
		ListTags:            defaultClientTimeWait,
		CreateTag:           defaultClientTimeWait,
		GetTagById:          defaultClientTimeWait,
		GetTagBySlug:        defaultClientTimeWait,
		UpdateTag:           defaultClientTimeWait,
		DeleteTag:           defaultClientTimeWait,
		ListTagsByProductId: defaultClientTimeWait,
		AddProductTag:       defaultClientTimeWait,
		RemoveProductTag:    defaultClientTimeWait,
	}
}

func reviewTimeoutConfig() reviewV1.ClientTimeoutConfig {
	return reviewV1.ClientTimeoutConfig{
		CreateReview:           defaultClientTimeout,
		GetReviewById:          defaultClientTimeout,
		ListReviewsByProductId: defaultClientTimeout,
		GetProductRatingStats:  defaultClientTimeout,
		DeleteMyReview:         defaultClientTimeout,
		ListReviews:            defaultClientTimeout,
		ModerateReview:         defaultClientTimeout,
		DeleteReview:           defaultClientTimeout,
	}
}

func reviewTimeWaitConfig() reviewV1.ClientTimeWaitConfig {
	return reviewV1.ClientTimeWaitConfig{
		CreateReview:           defaultClientTimeWait,
		GetReviewById:          defaultClientTimeWait,
		ListReviewsByProductId: defaultClientTimeWait,
		GetProductRatingStats:  defaultClientTimeWait,
		DeleteMyReview:         defaultClientTimeWait,
		ListReviews:            defaultClientTimeWait,
		ModerateReview:         defaultClientTimeWait,
		DeleteReview:           defaultClientTimeWait,
	}
}

func imageTimeoutConfig() imageV1.ClientTimeoutConfig {
	return imageV1.ClientTimeoutConfig{
		UploadImages: uploadImagesClientTimeout,
		DeleteImages: defaultClientTimeout,
	}
}

func imageTimeWaitConfig() imageV1.ClientTimeWaitConfig {
	return imageV1.ClientTimeWaitConfig{
		UploadImages: defaultClientTimeWait,
		DeleteImages: defaultClientTimeWait,
	}
}

func promotionTimeoutConfig() promotionV1.ClientTimeoutConfig {
	return promotionV1.ClientTimeoutConfig{
		GetActivePromotions:    defaultClientTimeout,
		ValidatePromotion:      defaultClientTimeout,
		ListPromotions:         defaultClientTimeout,
		CreatePromotion:        defaultClientTimeout,
		GetPromotionById:       defaultClientTimeout,
		UpdatePromotion:        defaultClientTimeout,
		DeletePromotion:        defaultClientTimeout,
		GetPromotionUsageStats: defaultClientTimeout,
	}
}

func promotionTimeWaitConfig() promotionV1.ClientTimeWaitConfig {
	return promotionV1.ClientTimeWaitConfig{
		GetActivePromotions:    defaultClientTimeWait,
		ValidatePromotion:      defaultClientTimeWait,
		ListPromotions:         defaultClientTimeWait,
		CreatePromotion:        defaultClientTimeWait,
		GetPromotionById:       defaultClientTimeWait,
		UpdatePromotion:        defaultClientTimeWait,
		DeletePromotion:        defaultClientTimeWait,
		GetPromotionUsageStats: defaultClientTimeWait,
	}
}

func flashSaleTimeoutConfig() flashSaleV1.ClientTimeoutConfig {
	return flashSaleV1.ClientTimeoutConfig{
		GetActiveFlashSales: defaultClientTimeout,
		ListFlashSales:      defaultClientTimeout,
		CreateFlashSale:     defaultClientTimeout,
		GetFlashSaleById:    defaultClientTimeout,
		UpdateFlashSale:     defaultClientTimeout,
		DeleteFlashSale:     defaultClientTimeout,
	}
}

func flashSaleTimeWaitConfig() flashSaleV1.ClientTimeWaitConfig {
	return flashSaleV1.ClientTimeWaitConfig{
		GetActiveFlashSales: defaultClientTimeWait,
		ListFlashSales:      defaultClientTimeWait,
		CreateFlashSale:     defaultClientTimeWait,
		GetFlashSaleById:    defaultClientTimeWait,
		UpdateFlashSale:     defaultClientTimeWait,
		DeleteFlashSale:     defaultClientTimeWait,
	}
}

func bulkDiscountTimeoutConfig() bulkDiscountV1.ClientTimeoutConfig {
	return bulkDiscountV1.ClientTimeoutConfig{
		GetBulkDiscountTiersForProduct: defaultClientTimeout,
		ListBulkDiscountTiers:          defaultClientTimeout,
		CreateBulkDiscountTier:         defaultClientTimeout,
		GetBulkDiscountTierById:        defaultClientTimeout,
		UpdateBulkDiscountTier:         defaultClientTimeout,
		DeleteBulkDiscountTier:         defaultClientTimeout,
	}
}

func bulkDiscountTimeWaitConfig() bulkDiscountV1.ClientTimeWaitConfig {
	return bulkDiscountV1.ClientTimeWaitConfig{
		GetBulkDiscountTiersForProduct: defaultClientTimeWait,
		ListBulkDiscountTiers:          defaultClientTimeWait,
		CreateBulkDiscountTier:         defaultClientTimeWait,
		GetBulkDiscountTierById:        defaultClientTimeWait,
		UpdateBulkDiscountTier:         defaultClientTimeWait,
		DeleteBulkDiscountTier:         defaultClientTimeWait,
	}
}

func inventoryTimeoutConfig() inventoryV1.ClientTimeoutConfig {
	return inventoryV1.ClientTimeoutConfig{
		CheckStock:           defaultClientTimeout,
		GetStockInfo:         defaultClientTimeout,
		UpdateStock:          defaultClientTimeout,
		SetLowStockThreshold: defaultClientTimeout,
		SetAllowPreOrder:     defaultClientTimeout,
		ListLowStockVariants: defaultClientTimeout,
		GetStockMovements:    defaultClientTimeout,
		ReserveStock:         defaultClientTimeout,
		ReleaseStock:         defaultClientTimeout,
		DeductStock:          defaultClientTimeout,
		ReturnStock:          defaultClientTimeout,
	}
}

func inventoryTimeWaitConfig() inventoryV1.ClientTimeWaitConfig {
	return inventoryV1.ClientTimeWaitConfig{
		CheckStock:           defaultClientTimeWait,
		GetStockInfo:         defaultClientTimeWait,
		UpdateStock:          defaultClientTimeWait,
		SetLowStockThreshold: defaultClientTimeWait,
		SetAllowPreOrder:     defaultClientTimeWait,
		ListLowStockVariants: defaultClientTimeWait,
		GetStockMovements:    defaultClientTimeWait,
		ReserveStock:         defaultClientTimeWait,
		ReleaseStock:         defaultClientTimeWait,
		DeductStock:          defaultClientTimeWait,
		ReturnStock:          defaultClientTimeWait,
	}
}

func createProductConnection(address string, l *logger.Logger) (*grpc.ClientConn, func()) {
	grpcConn, err := createConnection(address)
	if err != nil {
		l.Error("Lỗi tạo kết nối gRPC", logger.Attr("error", err))
	}

	closeFunc := func() {
		if grpcConn != nil {
			closeConnection(grpcConn, l)
		}
	}

	return grpcConn, closeFunc
}

func InitProductModule(deps ProductModuleDeps) (productV1.Handler, func()) {
	grpcConn, closeFunc := createProductConnection(deps.Address, deps.Logger)
	clientMapper := &productV1.ClientMapperImpl{}
	client := productV1.NewClient(productV1.ClientDeps{
		Cc:       grpcConn,
		Mapper:   clientMapper,
		Timeout:  productTimeoutConfig(),
		TimeWait: productTimeWaitConfig(),
		Logger:   deps.Logger,
	})
	service := productV1.NewService(productV1.ServiceDeps{Client: client})
	handler := productV1.NewHandler(productV1.HandlerDeps{
		Service:    service,
		Mapper:     &productV1.HandlerMapperImpl{},
		Validation: deps.Validation,
	})
	return handler, closeFunc
}

func InitCategoryModule(deps CategoryModuleDeps) (categoryV1.Handler, func()) {
	grpcConn, closeFunc := createProductConnection(deps.Address, deps.Logger)
	client := categoryV1.NewClient(categoryV1.ClientDeps{
		Cc:       grpcConn,
		Mapper:   &categoryV1.ClientMapperImpl{},
		Timeout:  categoryTimeoutConfig(),
		TimeWait: categoryTimeWaitConfig(),
		Logger:   deps.Logger,
	})
	service := categoryV1.NewService(categoryV1.ServiceDeps{Client: client})
	handler := categoryV1.NewHandler(categoryV1.HandlerDeps{
		Service:    service,
		Mapper:     &categoryV1.HandlerMapperImpl{},
		Validation: deps.Validation,
	})
	return handler, closeFunc
}

func InitVariantModule(deps VariantModuleDeps) (variantV1.Handler, func()) {
	grpcConn, closeFunc := createProductConnection(deps.Address, deps.Logger)
	client := variantV1.NewClient(variantV1.ClientDeps{
		Cc:       grpcConn,
		Mapper:   &variantV1.ClientMapperImpl{},
		Timeout:  variantTimeoutConfig(),
		TimeWait: variantTimeWaitConfig(),
		Logger:   deps.Logger,
	})
	service := variantV1.NewService(variantV1.ServiceDeps{Client: client})
	handler := variantV1.NewHandler(variantV1.HandlerDeps{
		Service:    service,
		Mapper:     &variantV1.HandlerMapperImpl{},
		Validation: deps.Validation,
	})
	return handler, closeFunc
}

func InitTagModule(deps TagModuleDeps) (tagV1.Handler, func()) {
	grpcConn, closeFunc := createProductConnection(deps.Address, deps.Logger)
	client := tagV1.NewClient(tagV1.ClientDeps{
		Cc:       grpcConn,
		Mapper:   &tagV1.ClientMapperImpl{},
		Timeout:  tagTimeoutConfig(),
		TimeWait: tagTimeWaitConfig(),
		Logger:   deps.Logger,
	})
	service := tagV1.NewService(tagV1.ServiceDeps{Client: client})
	handler := tagV1.NewHandler(tagV1.HandlerDeps{
		Service:    service,
		Mapper:     &tagV1.HandlerMapperImpl{},
		Validation: deps.Validation,
	})
	return handler, closeFunc
}

func InitReviewModule(deps ReviewModuleDeps) (reviewV1.Handler, func()) {
	grpcConn, closeFunc := createProductConnection(deps.Address, deps.Logger)
	client := reviewV1.NewClient(reviewV1.ClientDeps{
		Cc:       grpcConn,
		Mapper:   &reviewV1.ClientMapperImpl{},
		Timeout:  reviewTimeoutConfig(),
		TimeWait: reviewTimeWaitConfig(),
		Logger:   deps.Logger,
	})
	service := reviewV1.NewService(reviewV1.ServiceDeps{Client: client})
	handler := reviewV1.NewHandler(reviewV1.HandlerDeps{
		Service:    service,
		Mapper:     &reviewV1.HandlerMapperImpl{},
		Validation: deps.Validation,
	})
	return handler, closeFunc
}

func InitImageModule(deps ImageModuleDeps) (imageV1.Handler, func()) {
	grpcConn, closeFunc := createProductConnection(deps.Address, deps.Logger)
	client := imageV1.NewClient(imageV1.ClientDeps{
		Cc:       grpcConn,
		Mapper:   &imageV1.ClientMapperImpl{},
		Timeout:  imageTimeoutConfig(),
		TimeWait: imageTimeWaitConfig(),
		Logger:   deps.Logger,
	})
	service := imageV1.NewService(imageV1.ServiceDeps{Client: client})
	handler := imageV1.NewHandler(imageV1.HandlerDeps{
		Service:    service,
		Mapper:     &imageV1.HandlerMapperImpl{},
		Validation: deps.Validation,
	})
	return handler, closeFunc
}

type InventoryModule struct {
	Handler           inventoryV1.Handler
	ManagementHandler inventoryV1.ManagementHandler
}

func InitInventoryModule(deps InventoryModuleDeps) (InventoryModule, func()) {
	grpcConn, closeFunc := createProductConnection(deps.Address, deps.Logger)

	client := inventoryV1.NewClient(inventoryV1.ClientDeps{
		Cc:       grpcConn,
		Mapper:   &inventoryV1.ClientMapperImpl{},
		Timeout:  inventoryTimeoutConfig(),
		TimeWait: inventoryTimeWaitConfig(),
		Logger:   deps.Logger,
	})

	service := inventoryV1.NewService(inventoryV1.ServiceDeps{
		Client: client,
	})

	handlerDeps := inventoryV1.HandlerDeps{
		Service:    service,
		Mapper:     &inventoryV1.HandlerMapperImpl{},
		Validation: deps.Validation,
	}

	return InventoryModule{
		Handler:           inventoryV1.NewHandler(handlerDeps),
		ManagementHandler: inventoryV1.NewManagementHandler(handlerDeps),
	}, closeFunc
}

func InitPromotionModule(deps PromotionModuleDeps) (promotionV1.Handler, func()) {
	grpcConn, closeFunc := createProductConnection(deps.Address, deps.Logger)
	client := promotionV1.NewClient(promotionV1.ClientDeps{
		Cc:       grpcConn,
		Mapper:   &promotionV1.ClientMapperImpl{},
		Timeout:  promotionTimeoutConfig(),
		TimeWait: promotionTimeWaitConfig(),
		Logger:   deps.Logger,
	})
	service := promotionV1.NewService(promotionV1.ServiceDeps{Client: client})
	handler := promotionV1.NewHandler(promotionV1.HandlerDeps{
		Service:    service,
		Mapper:     &promotionV1.HandlerMapperImpl{},
		Validation: deps.Validation,
	})
	return handler, closeFunc
}

func InitFlashSaleModule(deps FlashSaleModuleDeps) (flashSaleV1.Handler, func()) {
	grpcConn, closeFunc := createProductConnection(deps.Address, deps.Logger)
	client := flashSaleV1.NewClient(flashSaleV1.ClientDeps{
		Cc:       grpcConn,
		Mapper:   &flashSaleV1.ClientMapperImpl{},
		Timeout:  flashSaleTimeoutConfig(),
		TimeWait: flashSaleTimeWaitConfig(),
		Logger:   deps.Logger,
	})
	service := flashSaleV1.NewService(flashSaleV1.ServiceDeps{Client: client})
	handler := flashSaleV1.NewHandler(flashSaleV1.HandlerDeps{
		Service:    service,
		Mapper:     &flashSaleV1.HandlerMapperImpl{},
		Validation: deps.Validation,
	})
	return handler, closeFunc
}

func InitBulkDiscountModule(deps BulkDiscountModuleDeps) (bulkDiscountV1.Handler, func()) {
	grpcConn, closeFunc := createProductConnection(deps.Address, deps.Logger)
	client := bulkDiscountV1.NewClient(bulkDiscountV1.ClientDeps{
		Cc:       grpcConn,
		Mapper:   &bulkDiscountV1.ClientMapperImpl{},
		Timeout:  bulkDiscountTimeoutConfig(),
		TimeWait: bulkDiscountTimeWaitConfig(),
		Logger:   deps.Logger,
	})
	service := bulkDiscountV1.NewService(bulkDiscountV1.ServiceDeps{Client: client})
	handler := bulkDiscountV1.NewHandler(bulkDiscountV1.HandlerDeps{
		Service:    service,
		Mapper:     &bulkDiscountV1.HandlerMapperImpl{},
		Validation: deps.Validation,
	})
	return handler, closeFunc
}
