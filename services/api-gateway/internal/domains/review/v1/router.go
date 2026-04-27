package v1

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h Handler, authMw gin.HandlerFunc, authorizationMw gin.HandlerFunc) {
	v1Group := rg.Group("/v1")

	products := v1Group.Group("/products")
	{
		products.POST("/id/:productId/reviews", authMw, h.CreateReview)
		products.GET("/id/:productId/reviews", h.ListReviewsByProductId)
		products.GET("/id/:productId/reviews/stats", h.GetProductRatingStats)
	}

	reviews := v1Group.Group("/reviews")
	{
		reviews.GET("", authMw, authorizationMw, h.ListReviews)
		reviews.GET("/id/:reviewId", h.GetReviewById)
		reviews.DELETE("/id/:reviewId/my", authMw, h.DeleteMyReview)
		reviews.PATCH("/id/:reviewId/moderation", authMw, authorizationMw, h.ModerateReview)
		reviews.DELETE("/id/:reviewId", authMw, authorizationMw, h.DeleteReview)
	}
}
