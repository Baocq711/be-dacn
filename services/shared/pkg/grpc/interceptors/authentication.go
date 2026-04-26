package interceptors

import (
	"context"

	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	"github.com/google/uuid"
	rpc "google.golang.org/grpc"
)

func NewAuthInterceptor(publicMethods []string) rpc.UnaryServerInterceptor {
	publicMethodsMap := make(map[string]bool, len(publicMethods))
	for _, method := range publicMethods {
		publicMethodsMap[method] = true
	}

	grpc := grpc.New().WithComponent("AuthenticationInterceptor")

	return func(ctx context.Context, req any, info *rpc.UnaryServerInfo, handler rpc.UnaryHandler) (any, error) {
		if publicMethodsMap[info.FullMethod] {
			return handler(ctx, req)
		}

		md := metadata.GetRequestMetadataFromContext(ctx)

		if md.TokenId == uuid.Nil {
			return nil, grpc.Unauthenticated("Thông tin token không hợp lệ")
		}

		if md.UserId == uuid.Nil {
			return nil, grpc.Unauthenticated("Thông tin người dùng không hợp lệ")
		}

		return handler(ctx, req)
	}
}
