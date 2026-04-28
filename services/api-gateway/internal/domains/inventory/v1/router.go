package v1

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h Handler, mh ManagementHandler, authMw gin.HandlerFunc, authorizationMw gin.HandlerFunc) {
	v1Group := rg.Group("/v1")
	{
		inventoryGroup := v1Group.Group("/inventory")
		inventoryGroup.Use(authMw)
		{
			inventoryGroup.POST("/check-stock", h.CheckStock)
			inventoryGroup.GET("/variants/:variantId/stock", h.GetStockInfo)

			managementGroup := inventoryGroup.Group("/management")
			managementGroup.Use(authorizationMw)
			{
				managementGroup.PATCH("/variants/:variantId/stock", mh.UpdateStock)
				managementGroup.PATCH("/variants/:variantId/low-stock-threshold", mh.SetLowStockThreshold)
				managementGroup.PATCH("/variants/:variantId/allow-pre-order", mh.SetAllowPreOrder)
				managementGroup.GET("/low-stock-variants", mh.ListLowStockVariants)
				managementGroup.GET("/variants/:variantId/movements", mh.GetStockMovements)

				managementGroup.POST("/reserve", mh.ReserveStock)
				managementGroup.POST("/release", mh.ReleaseStock)
				managementGroup.POST("/deduct", mh.DeductStock)
				managementGroup.POST("/return", mh.ReturnStock)
			}
		}
	}
}
