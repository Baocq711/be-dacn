package v1

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h Handler, mh ManagementHandler, authMw gin.HandlerFunc, authorizationMw gin.HandlerFunc) {
	v1Group := rg.Group("/v1")
	{
		ordersGroup := v1Group.Group("/orders")
		ordersGroup.Use(authMw)
		{
			ordersGroup.GET("", h.ListMyOrders)
			ordersGroup.POST("", h.CreateOrder)
			ordersGroup.GET("/id/:orderId", h.GetOrder)
			ordersGroup.GET("/id/:orderId/relations", h.GetOrderRelationsByOrderId)
			ordersGroup.PATCH("/id/:orderId/cancel", h.CancelOrder)
			ordersGroup.POST("/id/:parentOrderId/exchange", h.CreateExchangeOrder)
			ordersGroup.POST("/id/:parentOrderId/return", h.CreateReturnOrder)

			managementGroup := ordersGroup.Group("/management")
			managementGroup.Use(authorizationMw)
			{
				managementGroup.GET("", mh.ListOrders)
				managementGroup.GET("/id/:orderId", mh.GetOrder)
				managementGroup.GET("/id/:orderId/relations", mh.GetOrderRelationsByOrderId)
				managementGroup.PATCH("/id/:orderId/status", mh.UpdateOrderStatus)
				managementGroup.DELETE("/id/:orderId", mh.SoftDeleteOrder)
				managementGroup.PATCH("/id/:orderId/restore", mh.RestoreOrder)
			}
		}
	}
}
