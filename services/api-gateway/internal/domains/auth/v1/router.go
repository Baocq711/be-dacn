package v1

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h Handler, authMw gin.HandlerFunc) {
	v1Group := rg.Group("/v1")
	{
		authGroup := v1Group.Group("/auth")
		{
			authGroup.POST("/sign-in", h.SignIn)

			signUpGroup := authGroup.Group("/sign-up")
			{
				signUpGroup.POST("", h.SignUp)
				signUpGroup.POST("/otp", h.SendSignUpOtp)
			}

			authGroup.POST("/forgot-password", h.ForgotPassword)
			authGroup.POST("/reset-password", h.ResetPassword)

			authGroup.POST("/refresh-token", h.RefreshToken)

			googleGroup := authGroup.Group("/google")
			{
				googleGroup.GET("", h.StartGoogleLogin)
				googleGroup.GET("/callback", h.GoogleCallback)
			}

			authenticatedGroup := authGroup.Group("")
			authenticatedGroup.Use(authMw)
			{
				authenticatedGroup.POST("/sign-out", h.SignOut)
				authenticatedGroup.PUT("/change-password", h.ChangePassword)
			}
		}
	}
}
