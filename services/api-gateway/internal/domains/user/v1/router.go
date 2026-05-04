package v1

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h Handler, authMw gin.HandlerFunc) {
	v1Group := rg.Group("/v1")
	{
		userGroup := v1Group.Group("/users")
		userGroup.Use(authMw)
		{
			userGroup.GET("/me", h.GetMe)
			userGroup.GET("/me/permissions", h.GetMyPermissions)
			userGroup.PATCH("/me", h.UpdateMe)
			userGroup.PUT("/avatar", h.UploadAvatar)
		}
	}
}
