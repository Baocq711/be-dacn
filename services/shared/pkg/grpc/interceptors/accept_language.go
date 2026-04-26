package interceptors

import (
	"context"

	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	ut "github.com/go-playground/universal-translator"
	"golang.org/x/text/language"
	"google.golang.org/grpc"
)

type AcceptLanguageInterceptorParams struct {
	Uni *ut.UniversalTranslator
}

func NewAcceptLanguageInterceptor(params AcceptLanguageInterceptorParams) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		md := metadata.GetRequestMetadataFromContext(ctx)

		tags, _, _ := language.ParseAcceptLanguage(md.AcceptLanguage)

		var locales []string
		for _, tag := range tags {
			locales = append(locales, tag.String())

			base, _ := tag.Base()
			locales = append(locales, base.String())
		}

		trans, _ := params.Uni.FindTranslator(locales...)
		ctx = context.WithValue(ctx, "translator", trans)

		res, err := handler(ctx, req)
		return res, err
	}
}
