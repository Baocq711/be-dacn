package middlewares

import (
	"runtime/debug"

	"github.com/Baocq711/be-dacn/shared/pkg/errors/http"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/gin-gonic/gin"
)

type PanicDependencies struct {
	Logger *logger.Logger
}

func NewPanic(deps PanicDependencies) gin.HandlerFunc {
	httpCfg := http.New().WithComponent("PanicHandlerMiddleware")
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				err := httpCfg.InternalServerError()
				deps.Logger.Error("Panic recovered", logger.Any("panic", r), logger.Any("stacktrace", string(debug.Stack())))
				c.AbortWithStatusJSON(err.StatusCode, err)
			}
		}()
		c.Next()
	}
}
