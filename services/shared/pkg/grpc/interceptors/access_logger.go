package interceptors

import (
	"context"
	"log/slog"
	"time"

	grpcErr "github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/google/uuid"
	"google.golang.org/grpc"
)

type AccessLoggerInterceptorParams struct {
	Logger *logger.Logger
}

func NewAccessLoggerInterceptor(params AccessLoggerInterceptorParams) grpc.UnaryServerInterceptor {
	l := params.Logger.WithComponent("AccessLoggerInterceptor")
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		method := info.FullMethod
		requestMetadata := metadata.GetRequestMetadataFromContext(ctx)

		res, err := handler(ctx, req)

		latency := time.Since(start)

		attrs := []slog.Attr{
			logger.Attr("Method", method),
			logger.Attr("RequestId", requestMetadata.RequestId),
			logger.Attr("CorrelationId", requestMetadata.CorrelationId),
			logger.Attr("ClientIP", requestMetadata.IP),
			logger.Attr("UserAgent", requestMetadata.UserAgent),
			logger.Attr("Latency", latency),
		}
		if requestMetadata.TokenId != uuid.Nil {
			attrs = append(attrs, logger.Attr("TokenId", requestMetadata.TokenId))
		}
		if requestMetadata.UserId != uuid.Nil {
			attrs = append(attrs, logger.Attr("UserId", requestMetadata.UserId))
		}
		if err != nil {
			attrs = append(attrs, logger.Attr("Error", err.Error()))
			if grpcErr, ok := err.(*grpcErr.Error); ok {
				attrs = append(attrs, logger.Attr("Code", grpcErr.GRPCCode()))
			}
		}
		l.Info("Access log", attrs...)

		return res, err
	}
}
