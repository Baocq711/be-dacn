package interceptors_v1

import (
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/interceptors"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	ut "github.com/go-playground/universal-translator"
	"google.golang.org/grpc"
)

func getPublicMethods() []string {
	return []string{
		"/address.v1.AddressService/GetAllProvinces",
		"/address.v1.AddressService/GetDistrictsByProvinceCode",
		"/address.v1.AddressService/GetWardsByDistrictCode",
		"/address.v1.AddressService/GetProviderLocationCode",
		"/address.v1.AddressService/CalculateShippingFee",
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
