package v1

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h Handler, authMw gin.HandlerFunc) {
	v1Group := rg.Group("/v1")
	{
		wishlistGroup := v1Group.Group("/wishlist")
		wishlistGroup.Use(authMw)
		{
			wishlistGroup.GET("", h.GetWishlist)
			wishlistGroup.POST("", h.AddToWishlist)
			wishlistGroup.DELETE("", h.RemoveFromWishlist)
		}
	}
}
