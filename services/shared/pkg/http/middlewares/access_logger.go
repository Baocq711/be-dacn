package middlewares

import (
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/errors/http"
	"github.com/Baocq711/be-dacn/shared/pkg/http/metadata"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AccessLoggerDependencies struct {
	Logger *logger.Logger
}

func NewAccessLogger(deps AccessLoggerDependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		method := c.Request.Method
		raw := c.Request.URL.RawQuery
		if raw != "" {
			path = strings.Join([]string{path, raw}, "?")
		}
		requestMetadata, ok := metadata.GetRequestMetadata(c.Request.Context())
		if !ok {
			deps.Logger.Error("Failed to get request metadata from context")
		}

		c.Next()
		start := time.Now()
		latency := time.Since(start)

		statusCode := c.Writer.Status()

		attr := []slog.Attr{
			logger.Attr("Method", method),
			logger.Attr("Path", path),
			logger.Attr("StatusCode", statusCode),
			logger.Attr("RequestId", requestMetadata.RequestId),
			logger.Attr("CorrelationId", requestMetadata.CorrelationId),
			logger.Attr("ClientIP", requestMetadata.IP),
			logger.Attr("UserAgent", requestMetadata.UserAgent),
			logger.Attr("Latency", latency),
		}

		if requestMetadata.TokenId != uuid.Nil {
			attr = append(attr, logger.Attr("TokenId", requestMetadata.TokenId))
		}
		if requestMetadata.UserId != uuid.Nil {
			attr = append(attr, logger.Attr("UserId", requestMetadata.UserId))
		}

		level := "INFO"
		if err := c.Errors.Last(); err != nil {
			fmt.Println(err.Error())
			if httpErr, ok := err.Err.(*http.Error); ok {
				attr = append(attr, logger.Attr("Error", httpErr.Error()))
				level = httpErr.GetLogLevel()
			}
		}
		switch level {
		case "INFO":
			deps.Logger.Info("Access log", attr...)
		case "ERROR":
			deps.Logger.Error("Access log", attr...)
		case "WARN":
			deps.Logger.Warn("Access log", attr...)
		case "DEBUG":
			deps.Logger.Debug("Access log", attr...)
		default:
			deps.Logger.Info("Access log", attr...)
		}
	}
}
