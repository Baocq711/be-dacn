package middlewares

import (
	"github.com/Baocq711/be-dacn/shared/pkg/errors/http"
	"github.com/Baocq711/be-dacn/shared/pkg/http/metadata"
	"github.com/gin-gonic/gin"
)

func NewAuthorization() gin.HandlerFunc {
	httpCfg := http.New().WithComponent("AuthorizationMiddleware")
	return func(c *gin.Context) {
		if c.Request.Method == "OPTIONS" {
			c.Next()
			return
		}

		ctx := c.Request.Context()
		_, ok := metadata.GetRequestMetadata(ctx)
		if !ok {
			httpErr := httpCfg.InternalServerError().AsError().WithLoggerMessage("Không thể lấy metadata từ request")
			c.Error(httpErr)
			c.Abort()
			return
		}

		if false {
			httpErr := httpCfg.ForbiddenError("Bạn không có quyền truy cập tài nguyên này").AsWarn()
			c.Error(httpErr)
			c.Abort()
			return
		}

		c.Next()
	}
}
