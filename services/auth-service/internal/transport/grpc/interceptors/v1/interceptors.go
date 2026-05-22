package interceptors_v1

import (
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/interceptors"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	ut "github.com/go-playground/universal-translator"
	"google.golang.org/grpc"
)

func getPublicMethods() []string {
	return []string{
		// Auth
		"/auth.v1.AuthService/SignIn",
		"/auth.v1.AuthService/SignUp",
		"/auth.v1.AuthService/RefreshToken",
		"/auth.v1.AuthService/SendSignUpOtp",
		"/auth.v1.AuthService/SendForgotPasswordOtp",
		"/auth.v1.AuthService/ResetPassword",
		"/auth.v1.AuthService/GetGoogleAuthUrl",
		"/auth.v1.AuthService/GoogleCallback",

		// Internal RPC (server-to-server, không bắt buộc user token).
		// Bảo vệ bằng network boundary, không phải JWT user.
		"/auth.v1.PermissionInternalService/GetPermissionsByCodes",
		"/auth.v1.RoleInternalService/GetUserRole",
		"/auth.v1.RoleInternalService/CheckRolePermissions",
		"/auth.v1.RoleInternalService/GetRolePermissions",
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
