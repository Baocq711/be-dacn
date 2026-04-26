package middlewares

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type CORSConfig struct {
	AllowOrigins     []string
	AllowMethods     []string
	AllowHeaders     []string
	ExposeHeaders    []string
	AllowCredentials bool
	MaxAge           time.Duration
}

type CORSDependencies struct {
	Config CORSConfig
}

func NewCORS(deps CORSDependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		cors.New(cors.Config{
			AllowOrigins:     deps.Config.AllowOrigins,
			AllowMethods:     deps.Config.AllowMethods,
			AllowHeaders:     deps.Config.AllowHeaders,
			ExposeHeaders:    deps.Config.ExposeHeaders,
			AllowCredentials: deps.Config.AllowCredentials,
			MaxAge:           deps.Config.MaxAge,
		})

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
