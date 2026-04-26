package middlewares

import (
	"github.com/Baocq711/be-dacn/shared/pkg/http/metadata"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func NewMetadata() gin.HandlerFunc {
	return func(c *gin.Context) {
		var requestMetadata metadata.RequestMetadata

		requestMetadata.RequestId, _ = uuid.NewV7()
		requestMetadata.CorrelationId, _ = uuid.NewV7()
		requestMetadata.Method = c.Request.Method
		requestMetadata.Path = c.Request.URL.Path
		requestMetadata.IP = c.ClientIP()
		requestMetadata.UserAgent = c.Request.UserAgent()
		requestMetadata.AcceptLanguage = c.GetHeader("Accept-Language")

		ctx := c.Request.Context()
		c.Request = c.Request.WithContext(metadata.WithRequestMetadata(ctx, requestMetadata))

		c.Next()
	}
}
