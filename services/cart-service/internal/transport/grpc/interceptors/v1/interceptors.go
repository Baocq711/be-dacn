package interceptors_v1

import (
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/interceptors"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	ut "github.com/go-playground/universal-translator"
	"google.golang.org/grpc"
)

func getPublicMethods() []string {
	return []string{
		// Internal RPC (server-to-server, không bắt buộc user token).
		// Bảo vệ bằng network boundary, không phải JWT user.
		"/cart.v1.CartInternalService/GetCartForCheckout",
		"/cart.v1.CartInternalService/ClearCartAfterCheckout",
	}
}

type InterceptorsDeps struct {
	Logger *logger.Logger
	Uni    *ut.UniversalTranslator
}

func GetAllInterceptors(deps InterceptorsDeps) []grpc.UnaryServerInterceptor {
	panicInterceptorParams := interceptors.PanicInterceptorParams{
		Logger: deps.Logger.WithComponent("PanicInterceptor"),
	}
	metadataInterceptorParams := interceptors.MetadataInterceptorParams{
		Logger: deps.Logger.WithComponent("MetadataInterceptor"),
	}
	accessLoggerInterceptorParams := interceptors.AccessLoggerInterceptorParams{
		Logger: deps.Logger.WithComponent("AccessLoggerInterceptor"),
	}
	acceptLanguageInterceptorParams := interceptors.AcceptLanguageInterceptorParams{
		Uni: deps.Uni,
	}

	return []grpc.UnaryServerInterceptor{
		interceptors.NewPanicInterceptor(panicInterceptorParams),
		interceptors.NewMetadataInterceptor(metadataInterceptorParams),
		interceptors.NewAccessLoggerInterceptor(accessLoggerInterceptorParams),
		interceptors.NewAuthInterceptor(getPublicMethods()),
		interceptors.NewAcceptLanguageInterceptor(acceptLanguageInterceptorParams),
	}
}
