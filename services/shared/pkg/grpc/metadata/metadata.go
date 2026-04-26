package metadata

import (
	"context"
	"log/slog"

	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	ut "github.com/go-playground/universal-translator"
	"github.com/google/uuid"
	"google.golang.org/grpc/metadata"
)

const (
	RequestMetadataKey = "request-metadata"
)

type RequestMetadata struct {
	RequestId      uuid.UUID
	GRPCMethod     string
	CorrelationId  uuid.UUID
	IP             string
	UserAgent      string
	TokenId        uuid.UUID
	UserId         uuid.UUID
	RoleId         uuid.UUID
	AcceptLanguage string
}

func (m *RequestMetadata) LogAttrs() []slog.Attr {
	attrs := make([]slog.Attr, 0, 9)

	if m.UserId != uuid.Nil {
		attrs = append(attrs, slog.String(logger.FieldUserId, m.UserId.String()))
	}
	if m.IP != "" {
		attrs = append(attrs, slog.String(logger.FieldIP, m.IP))
	}
	if m.UserAgent != "" {
		attrs = append(attrs, slog.String(logger.FieldUserAgent, m.UserAgent))
	}
	if m.CorrelationId != uuid.Nil {
		attrs = append(attrs, slog.String(logger.FieldCorrelationId, m.CorrelationId.String()))
	}
	if m.TokenId != uuid.Nil {
		attrs = append(attrs, slog.String(logger.FieldTokenId, m.TokenId.String()))
	}
	if m.AcceptLanguage != "" {
		attrs = append(attrs, slog.String(logger.FieldAcceptLanguage, m.AcceptLanguage))
	}
	if m.GRPCMethod != "" {
		attrs = append(attrs, slog.String(logger.FieldGRPCMethod, m.GRPCMethod))
	}
	if m.RequestId != uuid.Nil {
		attrs = append(attrs, slog.String(logger.FieldRequestId, m.RequestId.String()))
	}

	return attrs
}

func GetRequestMetadataFromContext(ctx context.Context) RequestMetadata {
	return ctx.Value(RequestMetadataKey).(RequestMetadata)
}

func GetRequestMetadataValue(ctx context.Context, key string) string {
	metadata, _ := metadata.FromIncomingContext(ctx)
	if metadata == nil {
		return ""
	}
	if vals := metadata.Get(key); len(vals) > 0 {
		return vals[0]
	}
	return ""
}

func GetTranslatorFromContext(ctx context.Context) ut.Translator {
	if trans, ok := ctx.Value("translator").(ut.Translator); ok {
		return trans
	}
	return nil
}
