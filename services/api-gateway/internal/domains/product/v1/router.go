package v1

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h Handler, authMw gin.HandlerFunc, authorizationMw gin.HandlerFunc) {
	v1Group := rg.Group("/v1")
	products := v1Group.Group("/products")
	{
		products.GET("", h.ListProducts)
		products.GET("/search", h.SearchProducts)
		products.GET("/autocomplete", h.AutocompleteProducts)
		products.POST("", authMw, authorizationMw, h.CreateProduct)
		products.GET("/id/:productId", h.GetProductById)
		products.GET("/slug/:slug", h.GetProductBySlug)
		products.PATCH("/id/:productId", authMw, authorizationMw, h.UpdateProduct)
		products.DELETE("/id/:productId", authMw, authorizationMw, h.DeleteProduct)
		products.POST("/virtual-try-on", authMw, h.VirtualTryOn)
	}
}
