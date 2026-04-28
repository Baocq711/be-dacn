package v1

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h Handler, mh ManagementHandler, authMw gin.HandlerFunc, authorizationMw gin.HandlerFunc) {
	v1Group := rg.Group("/v1")
	{
		loyaltyGroup := v1Group.Group("/loyalty")
		loyaltyGroup.Use(authMw)
		{
			loyaltyGroup.GET("/users/:userId/balance", h.GetPointsBalance)
			loyaltyGroup.GET("/users/:userId/history", h.GetPointHistory)
			loyaltyGroup.POST("/earn", h.EarnPoints)
			loyaltyGroup.POST("/redeem", h.RedeemPoints)
			loyaltyGroup.POST("/refund", h.RefundPoints)

			managementGroup := loyaltyGroup.Group("/management")
			managementGroup.Use(authorizationMw)
			{
				managementGroup.POST("/adjust", mh.AdjustPoints)
			}
		}
	}
}
