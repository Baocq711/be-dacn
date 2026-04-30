package v1

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h Handler, authMw gin.HandlerFunc, authorizationMw gin.HandlerFunc) {
	v1Group := rg.Group("/v1")
	{
		cartGroup := v1Group.Group("/cart")
		cartGroup.Use(authMw)
		{
			cartGroup.GET("", h.GetCart)
			cartGroup.POST("/items", h.AddToCart)
			cartGroup.PATCH("/items/:cartItemId", h.UpdateCartItem)
			cartGroup.DELETE("/items/:cartItemId", h.RemoveFromCart)
			cartGroup.DELETE("", h.ClearCart)
		}

		cartsGroup := v1Group.Group("/carts")
		cartsGroup.Use(authMw)
		{
			cartsGroup.GET("/id/:cartId", h.GetCartById)
			cartsGroup.POST("/id/:cartId/items", h.AddToCartById)
			cartsGroup.DELETE("/id/:cartId", h.ClearCartById)

			managementGroup := cartsGroup.Group("/management")
			managementGroup.Use(authorizationMw)
			{
				managementGroup.GET("", h.GetAllCarts)
			}
		}
	}
}
