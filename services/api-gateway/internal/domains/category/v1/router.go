package v1

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h Handler, authMw gin.HandlerFunc, authorizationMw gin.HandlerFunc) {
	v1Group := rg.Group("/v1")
	categories := v1Group.Group("/categories")
	{
		categories.GET("", h.ListCategories)
		categories.POST("", authMw, authorizationMw, h.CreateCategory)
		categories.GET("/id/:categoryId", h.GetCategoryById)
		categories.GET("/slug/:slug", h.GetCategoryBySlug)
		categories.PATCH("/id/:categoryId", authMw, authorizationMw, h.UpdateCategory)
		categories.DELETE("/id/:categoryId", authMw, authorizationMw, h.DeleteCategory)
	}
}
