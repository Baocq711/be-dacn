package metadata

import (
	"context"

	"github.com/Baocq711/be-dacn/shared/pkg/constants"
	"github.com/google/uuid"
	"google.golang.org/grpc/metadata"
)

type RequestMetadata struct {
	RequestId      uuid.UUID
	Method         string
	Path           string
	CorrelationId  uuid.UUID
	IP             string
	UserAgent      string
	TokenId        uuid.UUID
	UserId         uuid.UUID
	RoleId         uuid.UUID
	AcceptLanguage string
}

var forwardMetadataKeys = []string{
	constants.HeaderRequestId,
	constants.HeaderCorrelationId,
	constants.HeaderUserId,
	constants.HeaderTokenId,
	constants.HeaderRoleId,
	constants.HeaderUserAgent,
	constants.HeaderIP,
	constants.HeaderLanguage,
}

type requestMetadataKey struct{}

func WithRequestMetadata(ctx context.Context, md RequestMetadata) context.Context {
	return context.WithValue(ctx, requestMetadataKey{}, md)
}

func GetRequestMetadata(ctx context.Context) (RequestMetadata, bool) {
	md, ok := ctx.Value(requestMetadataKey{}).(RequestMetadata)
	return md, ok
}

func AttachOutgoingMetadata(ctx context.Context, extra map[string]string) context.Context {
	outMD := metadata.MD{}

	if reqMD, ok := GetRequestMetadata(ctx); ok {
		if reqMD.UserId != uuid.Nil {
			outMD.Set(constants.HeaderUserId, reqMD.UserId.String())
		}
		if reqMD.CorrelationId != uuid.Nil {
			outMD.Set(constants.HeaderCorrelationId, reqMD.CorrelationId.String())
		} else {
			newCorrelationId, _ := uuid.NewV7()
			outMD.Set(constants.HeaderCorrelationId, newCorrelationId.String())
		}
		if reqMD.TokenId != uuid.Nil {
			outMD.Set(constants.HeaderTokenId, reqMD.TokenId.String())
		}
		if reqMD.RoleId != uuid.Nil {
			outMD.Set(constants.HeaderRoleId, reqMD.RoleId.String())
		}
		if reqMD.IP != "" {
			outMD.Set(constants.HeaderIP, reqMD.IP)
		}
		if reqMD.UserAgent != "" {
			outMD.Set(constants.HeaderUserAgent, reqMD.UserAgent)
		}
		if reqMD.AcceptLanguage != "" {
			outMD.Set(constants.HeaderLanguage, reqMD.AcceptLanguage)
		}
	}

	if inMD, ok := metadata.FromIncomingContext(ctx); ok {
		for _, key := range forwardMetadataKeys {
			values := inMD.Get(key)
			if len(values) > 0 {
				outMD[key] = append([]string(nil), values...)
			}
		}
	}

	for k, v := range extra {
		if v == "" {
			continue
		}
		outMD.Set(k, v)
	}

	if existingOutMD, ok := metadata.FromOutgoingContext(ctx); ok {
		outMD = metadata.Join(existingOutMD, outMD)
	}

	return metadata.NewOutgoingContext(ctx, outMD)
}
