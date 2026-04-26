package interceptors_v1

import (
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/interceptors"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	ut "github.com/go-playground/universal-translator"
	"google.golang.org/grpc"
)

func getPublicMethods() []string {
	return []string{
		"/auth.v1.AuthService/SignIn",
		"/auth.v1.AuthService/SignUp",
		"/auth.v1.AuthService/RefreshToken",
		"/auth.v1.AuthService/SendSignUpOtp",
		"/auth.v1.AuthService/GetGoogleAuthUrl",
		"/auth.v1.AuthService/GoogleCallback",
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
	metaDataInterceptorParams := interceptors.MetadataInterceptorParams{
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
		interceptors.NewMetadataInterceptor(metaDataInterceptorParams),
		interceptors.NewAccessLoggerInterceptor(accessLoggerInterceptorParams),
		interceptors.NewAuthInterceptor(getPublicMethods()),
		interceptors.NewAcceptLanguageInterceptor(acceptLanguageInterceptorParams),
	}
}
