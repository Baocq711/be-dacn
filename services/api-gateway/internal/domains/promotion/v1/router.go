package v1

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h Handler, authMw gin.HandlerFunc, authorizationMw gin.HandlerFunc) {
	promotions := rg.Group("/v1/promotions")
	{
		promotions.GET("/active", h.GetActivePromotions)
		promotions.POST("/validate", authMw, h.ValidatePromotion)
		promotions.GET("", authMw, authorizationMw, h.ListPromotions)
		promotions.POST("", authMw, authorizationMw, h.CreatePromotion)
		promotions.GET("/id/:promotionId", authMw, authorizationMw, h.GetPromotionById)
		promotions.PATCH("/id/:promotionId", authMw, authorizationMw, h.UpdatePromotion)
		promotions.DELETE("/id/:promotionId", authMw, authorizationMw, h.DeletePromotion)
		promotions.GET("/id/:promotionId/usage-stats", authMw, authorizationMw, h.GetPromotionUsageStats)
	}
}
