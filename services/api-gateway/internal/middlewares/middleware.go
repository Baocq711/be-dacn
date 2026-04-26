package middlewares

import (
	"time"

	"github.com/Baocq711/be-dacn/api-gateway/pkg/constants"
	"github.com/Baocq711/be-dacn/shared/pkg/http/middlewares"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/token"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

const (
	PanicHandlerMiddleware   = "PanicHandlerMiddleware"
	MetadataMiddleware       = "MetadataMiddleware"
	ErrorHandlerMiddleware   = "ErrorHandlerMiddleware"
	AccessLoggerMiddleware   = "AccessLoggerMiddleware"
	CORSMiddleware           = "CORSMiddleware"
	RateLimiterMiddleware    = "RateLimiterMiddleware"
	AuthenticationMiddleware = "AuthenticationMiddleware"
	AuthorizationMiddleware  = "AuthorizationMiddleware"
)

type Dependencies struct {
	Token token.Verifier
	Redis *redis.Client
}

func SetupMiddlewares(r *gin.Engine, l *logger.Logger, deps Dependencies) map[string]gin.HandlerFunc {
	defer func() {
		l.Info("All middlewares loaded")
	}()
	var middlewaresMap map[string]gin.HandlerFunc = make(map[string]gin.HandlerFunc, 8)

	panicDeps := middlewares.PanicDependencies{
		Logger: l.WithComponent("PanicHandlerMiddleware"),
	}
	panicMiddleware := middlewares.NewPanic(panicDeps)
	middlewaresMap[PanicHandlerMiddleware] = panicMiddleware

	metadataMiddleware := middlewares.NewMetadata()
	middlewaresMap[MetadataMiddleware] = metadataMiddleware

	errorHandlerMiddleware := middlewares.NewErrorHandler()
	middlewaresMap[ErrorHandlerMiddleware] = errorHandlerMiddleware

	accessLoggerDeps := middlewares.AccessLoggerDependencies{
		Logger: l.WithComponent("AccessLoggerMiddleware"),
	}
	accessLoggerMiddleware := middlewares.NewAccessLogger(accessLoggerDeps)
	middlewaresMap[AccessLoggerMiddleware] = accessLoggerMiddleware

	corsDeps := middlewares.CORSDependencies{
		Config: middlewares.CORSConfig{
			AllowOrigins: []string{
				"http://localhost:3000",
			},
			AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"},
			AllowHeaders: []string{
				"Origin",
				"Content-Type",
				"Accept",
				"Authorization",
				"X-Requested-With",
				"X-CSRF-Token",
			},
			ExposeHeaders: []string{
				"Content-Length",
				"Content-Disposition",
			},
			AllowCredentials: true,
			MaxAge:           12 * time.Hour,
		},
	}
	corsMiddleware := middlewares.NewCORS(corsDeps)
	middlewaresMap[CORSMiddleware] = corsMiddleware

	authenticationDeps := middlewares.AuthenticationDependencies{
		Token:          deps.Token,
		AccessTokenKey: constants.AccessTokenCookie,
	}
	authenticationMiddleware := middlewares.NewAuthentication(authenticationDeps)
	middlewaresMap[AuthenticationMiddleware] = authenticationMiddleware
	l.Info("Authentication Middleware loaded")

	authorizationMiddleware := middlewares.NewAuthorization()
	middlewaresMap[AuthorizationMiddleware] = authorizationMiddleware
	l.Info("Authorization Middleware loaded")

	r.Use(panicMiddleware)
	l.Info("Panic Handler Middleware loaded")
	r.Use(metadataMiddleware)
	l.Info("Metadata Middleware loaded")
	r.Use(accessLoggerMiddleware)
	l.Info("Access Logger Middleware loaded")
	r.Use(errorHandlerMiddleware)
	l.Info("Error Handler Middleware loaded")
	r.Use(corsMiddleware)
	l.Info("CORS Middleware loaded")

	if deps.Redis != nil {
		rateLimiterDeps := middlewares.RateLimiterDependencies{
			Redis: deps.Redis,
			Config: middlewares.RateLimiterConfig{
				MaxRequests: 100,
				Window:      1 * time.Minute,
			},
		}
		rateLimiterMiddleware := middlewares.NewRateLimiter(rateLimiterDeps)
		middlewaresMap[RateLimiterMiddleware] = rateLimiterMiddleware
		r.Use(rateLimiterMiddleware)
		l.Info("Rate Limiter Middleware loaded")
	}

	return middlewaresMap
}
