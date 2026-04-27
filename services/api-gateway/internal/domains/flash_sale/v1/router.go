package v1

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h Handler, authMw gin.HandlerFunc, authorizationMw gin.HandlerFunc) {
	flashSales := rg.Group("/v1/flash-sales")
	{
		flashSales.GET("/active", h.GetActiveFlashSales)
		flashSales.GET("", authMw, authorizationMw, h.ListFlashSales)
		flashSales.POST("", authMw, authorizationMw, h.CreateFlashSale)
		flashSales.GET("/id/:flashSaleId", authMw, authorizationMw, h.GetFlashSaleById)
		flashSales.PATCH("/id/:flashSaleId", authMw, authorizationMw, h.UpdateFlashSale)
		flashSales.DELETE("/id/:flashSaleId", authMw, authorizationMw, h.DeleteFlashSale)
	}
}
