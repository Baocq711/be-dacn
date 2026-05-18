package middlewares

import (
	"github.com/Baocq711/be-dacn/shared/pkg/constants"
	"github.com/Baocq711/be-dacn/shared/pkg/http/metadata"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func NewMetadata() gin.HandlerFunc {
	return func(c *gin.Context) {
		var requestMetadata metadata.RequestMetadata

		requestMetadata.RequestId, _ = uuid.NewV7()

		// Honor a client-supplied idempotency key for write operations.
		// Accepted as either `Idempotency-Key` (common convention) or
		// `X-Correlation-Id` (legacy alias used internally for tracing).
		// CorrelationId doubles as the idempotency key in CreateOrder, so a
		// retry that resends the same header collapses to one DB row.
		if key := c.GetHeader(constants.HeaderIdempotencyKey); key != "" {
			if parsed, err := uuid.Parse(key); err == nil {
				requestMetadata.CorrelationId = parsed
			}
		}
		if requestMetadata.CorrelationId == uuid.Nil {
			if key := c.GetHeader(constants.HeaderCorrelationId); key != "" {
				if parsed, err := uuid.Parse(key); err == nil {
					requestMetadata.CorrelationId = parsed
				}
			}
		}
		if requestMetadata.CorrelationId == uuid.Nil {
			requestMetadata.CorrelationId, _ = uuid.NewV7()
		}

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
