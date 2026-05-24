package v1

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h Handler, authMw gin.HandlerFunc, authorizationMw gin.HandlerFunc) {
	v1Group := rg.Group("/v1")

	images := v1Group.Group("/images")
	{
		images.POST("", authMw, authorizationMw, h.UploadImages)
		images.DELETE("", authMw, authorizationMw, h.DeleteImages)
	}

	reviews := v1Group.Group("/reviews")
	{
		reviews.POST("/images", authMw, authorizationMw, h.UploadReviewImages)
	}
}
