package v1

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h Handler, authMw gin.HandlerFunc, authorizationMw gin.HandlerFunc) {
	v1Group := rg.Group("/v1")

	products := v1Group.Group("/products")
	{
		products.GET("/id/:productId/variants", h.ListVariantsByProductId)
		products.POST("/id/:productId/variants", authMw, authorizationMw, h.CreateVariant)
	}

	variants := v1Group.Group("/variants")
	{
		variants.POST("", authMw, authorizationMw, h.CreateVariant)
		variants.GET("/id/:variantId", h.GetVariantById)
		variants.GET("/sku/:sku", h.GetVariantBySku)
		variants.PATCH("/id/:variantId", authMw, authorizationMw, h.UpdateVariant)
		variants.DELETE("/id/:variantId", authMw, authorizationMw, h.DeleteVariant)
	}
}
