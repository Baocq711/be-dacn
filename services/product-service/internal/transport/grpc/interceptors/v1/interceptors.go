package interceptors_v1

import (
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/interceptors"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	ut "github.com/go-playground/universal-translator"
	"google.golang.org/grpc"
)

func getPublicMethods() []string {
	return []string{
		// Product
		"/product.v1.ProductService/ListProducts",
		"/product.v1.ProductService/SearchProducts",
		"/product.v1.ProductService/AutocompleteProducts",
		"/product.v1.ProductService/GetProductById",
		"/product.v1.ProductService/GetProductBySlug",
		// Category
		"/product.v1.CategoryService/GetCategoryById",
		"/product.v1.CategoryService/GetCategoryBySlug",
		"/product.v1.CategoryService/ListCategories",
		// Variant
		"/product.v1.VariantService/GetVariantById",
		"/product.v1.VariantService/GetVariantBySku",
		"/product.v1.VariantService/ListVariantsByProductId",
		// Inventory
		"/product.v1.InventoryService/CheckStock",
		"/product.v1.InventoryService/GetStockInfo",
		// Review
		"/product.v1.ReviewService/GetReviewById",
		"/product.v1.ReviewService/ListReviewsByProductId",
		"/product.v1.ReviewService/GetProductRatingStats",
		// Tag
		"/product.v1.TagService/GetTagById",
		"/product.v1.TagService/GetTagBySlug",
		"/product.v1.TagService/ListTags",
		"/product.v1.TagService/ListTagsByProductId",
		// Promotion
		"/product.v1.PromotionService/GetActivePromotions",
		"/product.v1.PromotionService/ValidatePromotion",
		// Flash sale
		"/product.v1.FlashSaleService/GetActiveFlashSales",
		// Bulk discount
		"/product.v1.BulkDiscountService/GetBulkDiscountTiersForProduct",

		// Internal RPC (server-to-server, không bắt buộc user token).
		// Bảo vệ bằng network boundary, không phải JWT user.
		"/product.v1.ProductInternalService/GetProductsByIds",
		"/product.v1.VariantInternalService/GetVariantsByIds",
		"/product.v1.InventoryInternalService/ReserveStock",
		"/product.v1.InventoryInternalService/ReleaseStock",
		"/product.v1.InventoryInternalService/DeductStock",
		"/product.v1.InventoryInternalService/ReturnStock",
		"/product.v1.PromotionInternalService/RecordPromotionUsage",
		"/product.v1.FlashSaleInternalService/GetFlashSalePrices",
		"/product.v1.FlashSaleInternalService/IncrementFlashSaleItemSoldCount",
		"/product.v1.BulkDiscountInternalService/CalculateBulkDiscount",
	}
}

type InterceptorsDeps struct {
	Logger *logger.Logger
	Uni    *ut.UniversalTranslator
}

func GetAllInterceptors(deps InterceptorsDeps) []grpc.UnaryServerInterceptor {
	panicInterceptorParams := interceptors.PanicInterceptorParams{
		Logger: deps.Logger.WithComponent("PanicInterceptor"),
	}
	metaDataInterceptorParams := interceptors.MetadataInterceptorParams{
		Logger: deps.Logger.WithComponent("MetadataInterceptor"),
	}
	accessLoggerInterceptorParams := interceptors.AccessLoggerInterceptorParams{
		Logger: deps.Logger.WithComponent("AccessLoggerInterceptor"),
	}
	acceptLanguageInterceptorParams := interceptors.AcceptLanguageInterceptorParams{
		Uni: deps.Uni,
	}

	return []grpc.UnaryServerInterceptor{
		interceptors.NewPanicInterceptor(panicInterceptorParams),
		interceptors.NewMetadataInterceptor(metaDataInterceptorParams),
		interceptors.NewAccessLoggerInterceptor(accessLoggerInterceptorParams),
		interceptors.NewAuthInterceptor(getPublicMethods()),
		interceptors.NewAcceptLanguageInterceptor(acceptLanguageInterceptorParams),
	}
}
