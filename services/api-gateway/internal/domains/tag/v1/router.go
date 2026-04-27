package v1

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h Handler, authMw gin.HandlerFunc, authorizationMw gin.HandlerFunc) {
	v1Group := rg.Group("/v1")

	tags := v1Group.Group("/tags")
	{
		tags.GET("", h.ListTags)
		tags.POST("", authMw, authorizationMw, h.CreateTag)
		tags.GET("/id/:tagId", h.GetTagById)
		tags.GET("/slug/:slug", h.GetTagBySlug)
		tags.PATCH("/id/:tagId", authMw, authorizationMw, h.UpdateTag)
		tags.DELETE("/id/:tagId", authMw, authorizationMw, h.DeleteTag)
	}

	products := v1Group.Group("/products")
	{
		products.GET("/id/:productId/tags", h.ListTagsByProductId)
		products.PUT("/id/:productId/tags/id/:tagId", authMw, authorizationMw, h.AddProductTag)
		products.DELETE("/id/:productId/tags/id/:tagId", authMw, authorizationMw, h.RemoveProductTag)
	}
}
