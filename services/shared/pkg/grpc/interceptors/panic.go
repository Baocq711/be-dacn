package interceptors

import (
	"context"
	"runtime/debug"

	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	rpc "google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type PanicInterceptorParams struct {
	Logger *logger.Logger
}

func NewPanicInterceptor(params PanicInterceptorParams) rpc.UnaryServerInterceptor {
	grpc := grpc.New().AsError().WithComponent("PanicInterceptor")

	l := params.Logger.WithComponent("PanicInterceptor")
	return func(ctx context.Context, req any, info *rpc.UnaryServerInfo, handler rpc.UnaryHandler) (res any, err error) {
		defer func() {
			if r := recover(); r != nil {
				l.Error("Panic recovered in gRPC request", logger.String("Method", info.FullMethod), logger.Any("panic", r), logger.String("stack", string(debug.Stack())))
				err = grpc.WithErr(status.Error(codes.Unknown, "Internal Server Error"))
			}
		}()
		return handler(ctx, req)
	}
}
