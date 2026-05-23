package routes

import (
	"cmp"
	"fmt"
	"slices"

	addressV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/address/v1"
	authV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/auth/v1"
	bulkDiscountV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/bulk_discount/v1"
	cartV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/cart/v1"
	categoryV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/category/v1"
	flashSaleV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/flash_sale/v1"
	imageV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/image/v1"
	inventoryV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/inventory/v1"
	loyaltyV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/loyalty/v1"
	notificationV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/notification/v1"
	orderV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/order/v1"
	paymentV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/payment/v1"
	permissionV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/permission/v1"
	productV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/product/v1"
	promotionV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/promotion/v1"
	returnV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/return/v1"
	reviewV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/review/v1"
	roleV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/role/v1"
	shipmentV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/shipment/v1"
	tagV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/tag/v1"
	userV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/user/v1"
	variantV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/variant/v1"
	wishlistV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/wishlist/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/http"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/gin-gonic/gin"
)

type RegisterAllRoutesDeps struct {
	Router *gin.Engine
	Logger *logger.Logger

	AuthMiddleware          gin.HandlerFunc
	AuthorizationMiddleware gin.HandlerFunc
	AuthHandler             authV1.Handler
	UserHandler             userV1.Handler
	WishlistHandler         wishlistV1.Handler
	RoleHandler             roleV1.Handler
	PermissionHandler       permissionV1.Handler
	AddressHandler          addressV1.Handler
	CartHandler             cartV1.Handler
	ProductHandler          productV1.Handler
	CategoryHandler         categoryV1.Handler
	VariantHandler          variantV1.Handler
	ReviewHandler           reviewV1.Handler
	TagHandler              tagV1.Handler
	OrderHandler            orderV1.Handler
	PaymentHandler          paymentV1.Handler
	PaymentInternalHandler  paymentV1.InternalHandler
	ShipmentHandler         shipmentV1.Handler
	InventoryHandler        inventoryV1.Handler
	ImageHandler            imageV1.Handler
	PromotionHandler        promotionV1.Handler
	FlashSaleHandler        flashSaleV1.Handler
	BulkDiscountHandler     bulkDiscountV1.Handler
	LoyaltyHandler          loyaltyV1.Handler
	ReturnHandler           returnV1.Handler
	NotificationHandler    notificationV1.Handler

	OrderManagementHandler     orderV1.ManagementHandler
	PaymentManagementHandler   paymentV1.ManagementHandler
	ShipmentManagementHandler  shipmentV1.ManagementHandler
	InventoryManagementHandler inventoryV1.ManagementHandler
	LoyaltyManagementHandler   loyaltyV1.ManagementHandler
	ReturnManagementHandler    returnV1.ManagementHandler
}

func RegisterAllRoutes(deps RegisterAllRoutesDeps) {
	defer logAllRoutes(deps.Router, deps.Logger)
	defer deps.Router.NoRoute(func(c *gin.Context) {
		c.Error(http.New().NotFoundError("Không tìm thấy endpoint").AsWarn())
	})

	apiGroup := deps.Router.Group("/api")
	{
		authV1.RegisterRoutes(apiGroup, deps.AuthHandler, deps.AuthMiddleware)
		userV1.RegisterRoutes(apiGroup, deps.UserHandler, deps.AuthMiddleware, deps.AuthorizationMiddleware)
		wishlistV1.RegisterRoutes(apiGroup, deps.WishlistHandler, deps.AuthMiddleware)
		roleV1.RegisterRoutes(apiGroup, deps.RoleHandler, deps.AuthMiddleware, deps.AuthorizationMiddleware)
		permissionV1.RegisterRoutes(apiGroup, deps.PermissionHandler, deps.AuthMiddleware, deps.AuthorizationMiddleware)
		addressV1.RegisterRoutes(apiGroup, deps.AddressHandler, deps.AuthMiddleware)
		cartV1.RegisterRoutes(apiGroup, deps.CartHandler, deps.AuthMiddleware, deps.AuthorizationMiddleware)
		productV1.RegisterRoutes(apiGroup, deps.ProductHandler, deps.AuthMiddleware, deps.AuthorizationMiddleware)
		categoryV1.RegisterRoutes(apiGroup, deps.CategoryHandler, deps.AuthMiddleware, deps.AuthorizationMiddleware)
		variantV1.RegisterRoutes(apiGroup, deps.VariantHandler, deps.AuthMiddleware, deps.AuthorizationMiddleware)
		reviewV1.RegisterRoutes(apiGroup, deps.ReviewHandler, deps.AuthMiddleware, deps.AuthorizationMiddleware)
		tagV1.RegisterRoutes(apiGroup, deps.TagHandler, deps.AuthMiddleware, deps.AuthorizationMiddleware)
		orderV1.RegisterRoutes(apiGroup, deps.OrderHandler, deps.OrderManagementHandler, deps.AuthMiddleware, deps.AuthorizationMiddleware)
		paymentV1.RegisterRoutes(apiGroup, deps.PaymentHandler, deps.PaymentManagementHandler, deps.PaymentInternalHandler, deps.AuthMiddleware, deps.AuthorizationMiddleware)
		shipmentV1.RegisterRoutes(apiGroup, deps.ShipmentHandler, deps.ShipmentManagementHandler, deps.AuthMiddleware, deps.AuthorizationMiddleware)
		inventoryV1.RegisterRoutes(apiGroup, deps.InventoryHandler, deps.InventoryManagementHandler, deps.AuthMiddleware, deps.AuthorizationMiddleware)
		imageV1.RegisterRoutes(apiGroup, deps.ImageHandler, deps.AuthMiddleware, deps.AuthorizationMiddleware)
		promotionV1.RegisterRoutes(apiGroup, deps.PromotionHandler, deps.AuthMiddleware, deps.AuthorizationMiddleware)
		flashSaleV1.RegisterRoutes(apiGroup, deps.FlashSaleHandler, deps.AuthMiddleware, deps.AuthorizationMiddleware)
		bulkDiscountV1.RegisterRoutes(apiGroup, deps.BulkDiscountHandler, deps.AuthMiddleware, deps.AuthorizationMiddleware)
		loyaltyV1.RegisterRoutes(apiGroup, deps.LoyaltyHandler, deps.LoyaltyManagementHandler, deps.AuthMiddleware, deps.AuthorizationMiddleware)
		returnV1.RegisterRoutes(apiGroup, deps.ReturnHandler, deps.ReturnManagementHandler, deps.AuthMiddleware, deps.AuthorizationMiddleware)
		notificationV1.RegisterRoutes(apiGroup, deps.NotificationHandler, deps.AuthMiddleware)
	}
}

func logAllRoutes(r *gin.Engine, l *logger.Logger) {
	routes := r.Routes()
	slices.SortFunc(routes, func(a, b gin.RouteInfo) int {
		if n := cmp.Compare(a.Path, b.Path); n != 0 {
			return n
		}
		return cmp.Compare(a.Method, b.Method)
	})
	for _, route := range routes {
		l.Info(fmt.Sprintf("Register {%-6s %s} route", route.Method, route.Path))
	}
}
