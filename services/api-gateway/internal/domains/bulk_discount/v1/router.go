package v1

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h Handler, authMw gin.HandlerFunc, authorizationMw gin.HandlerFunc) {
	v1Group := rg.Group("/v1")

	products := v1Group.Group("/products")
	{
		products.GET("/id/:productId/bulk-discounts", h.GetBulkDiscountTiersForProduct)
	}

	bulkDiscounts := v1Group.Group("/bulk-discounts")
	{
		bulkDiscounts.GET("", authMw, authorizationMw, h.ListBulkDiscountTiers)
		bulkDiscounts.POST("", authMw, authorizationMw, h.CreateBulkDiscountTier)
		bulkDiscounts.GET("/id/:bulkDiscountTierId", authMw, authorizationMw, h.GetBulkDiscountTierById)
		bulkDiscounts.PATCH("/id/:bulkDiscountTierId", authMw, authorizationMw, h.UpdateBulkDiscountTier)
		bulkDiscounts.DELETE("/id/:bulkDiscountTierId", authMw, authorizationMw, h.DeleteBulkDiscountTier)
	}
}
