package v1

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h Handler, mh ManagementHandler, authMw gin.HandlerFunc, authorizationMw gin.HandlerFunc) {
	v1Group := rg.Group("/v1")
	{
		shipmentsGroup := v1Group.Group("/shipments")
		shipmentsGroup.Use(authMw)
		{
			shipmentsGroup.GET("/orders/:orderId", h.GetShipmentByOrderId)

			managementGroup := shipmentsGroup.Group("/management")
			managementGroup.Use(authorizationMw)
			{
				managementGroup.GET("", mh.ListShipments)
				managementGroup.GET("/id/:shipmentId", mh.GetShipment)
				managementGroup.GET("/orders/:orderId", mh.GetShipmentByOrderId)
				managementGroup.GET("/tracking/:trackingNumber", mh.GetShipmentByTrackingNumber)
				managementGroup.PATCH("/id/:shipmentId/status", mh.UpdateShipmentStatus)
				managementGroup.PATCH("/id/:shipmentId/tracking", mh.UpdateTrackingInfo)
				managementGroup.DELETE("/id/:shipmentId", mh.SoftDeleteShipment)
				managementGroup.PATCH("/id/:shipmentId/restore", mh.RestoreShipment)
			}
		}
	}
}
