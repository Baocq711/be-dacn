package middlewares

import (
	"github.com/Baocq711/be-dacn/shared/pkg/errors/http"
	"github.com/gin-gonic/gin"
)

func NewErrorHandler() gin.HandlerFunc {
	httpCfg := http.New().WithComponent("ErrorHandlerMiddleware")
	return func(c *gin.Context) {
		c.Next()
		if c.Writer.Written() {
			return
		}

		err := c.Errors.Last()
		if err == nil {
			return
		}

		if httpErr, ok := err.Err.(*http.Error); ok {
			if httpErr.StatusCode >= 500 {
				httpErr = httpErr.AsError()
			}
			c.AbortWithStatusJSON(httpErr.StatusCode, httpErr)
			return
		}

		internalErr := httpCfg.InternalServerError().AsError().WithLoggerMessage("Lỗi không xác định").WithErr(err.Err)
		c.AbortWithStatusJSON(internalErr.StatusCode, internalErr)
	}
}
