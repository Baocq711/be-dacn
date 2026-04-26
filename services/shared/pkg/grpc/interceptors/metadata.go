package interceptors

import (
	"context"

	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/google/uuid"
	"google.golang.org/grpc"
)

type MetadataInterceptorParams struct {
	Logger *logger.Logger
}

func NewMetadataInterceptor(params MetadataInterceptorParams) grpc.UnaryServerInterceptor {
	l := params.Logger.WithComponent("MetadataInterceptor")
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		var CorrelationId uuid.UUID

		if correlationId := metadata.GetRequestMetadataValue(ctx, "x-correlation-id"); correlationId == "" {
			CorrelationId, _ = uuid.NewV7()
		} else {
			parsedCorrelationId, err := uuid.Parse(correlationId)
			if err != nil {
				l.Warn("Invalid correlation Id, generating a new one", logger.String("CorrelationId", correlationId))
				CorrelationId, _ = uuid.NewV7()
			} else {
				CorrelationId = parsedCorrelationId
			}
		}

		requestId, _ := uuid.NewV7()

		userId, _ := uuid.Parse(metadata.GetRequestMetadataValue(ctx, "x-user-id"))
		tokenId, _ := uuid.Parse(metadata.GetRequestMetadataValue(ctx, "x-token-id"))
		roleId, _ := uuid.Parse(metadata.GetRequestMetadataValue(ctx, "x-role-id"))

		RequestMetadata := metadata.RequestMetadata{
			RequestId:      requestId,
			CorrelationId:  CorrelationId,
			UserId:         userId,
			IP:             metadata.GetRequestMetadataValue(ctx, "x-client-ip"),
			UserAgent:      metadata.GetRequestMetadataValue(ctx, "x-user-agent"),
			TokenId:        tokenId,
			RoleId:         roleId,
			AcceptLanguage: metadata.GetRequestMetadataValue(ctx, "x-accept-language"),
		}

		ctx = context.WithValue(ctx, metadata.RequestMetadataKey, RequestMetadata)

		return handler(ctx, req)
	}
}
