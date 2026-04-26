package middlewares

import (
	"github.com/Baocq711/be-dacn/shared/pkg/errors/http"
	"github.com/Baocq711/be-dacn/shared/pkg/http/metadata"
	"github.com/Baocq711/be-dacn/shared/pkg/token"
	"github.com/gin-gonic/gin"
)

type AuthenticationDependencies struct {
	Token          token.Verifier
	AccessTokenKey string
}

func NewAuthentication(deps AuthenticationDependencies) gin.HandlerFunc {
	httpCfg := http.New().WithComponent("AuthenticationMiddleware")
	return func(c *gin.Context) {
		if c.Request.Method == "OPTIONS" {
			c.Next()
			return
		}

		accessToken, err := c.Cookie(deps.AccessTokenKey)
		if err != nil || accessToken == "" {
			httpErr := httpCfg.UnauthorizedError().WithMessage("Không thể xác thực").AsWarn().WithLoggerMessage("Access token không tồn tại trong cookie")
			if err != nil {
				httpErr = httpErr.WithErr(err)
			}
			c.Error(httpErr)
			c.Abort()
			return
		}

		claims, err := deps.Token.VerifyAccessToken(accessToken)
		if err != nil {
			httpErr := httpCfg.UnauthorizedError().WithMessage("Không thể xác thực").AsWarn().WithLoggerMessage("Lỗi khi xác thực access token, cảnh báo giả token").WithErr(err)
			c.Error(httpErr)
			c.Abort()
			return
		}

		ctx := c.Request.Context()
		md, ok := metadata.GetRequestMetadata(ctx)
		if !ok {
			httpErr := httpCfg.InternalServerError().AsError().WithLoggerMessage("Không thể lấy metadata từ request")
			c.Error(httpErr)
			c.Abort()
			return
		}

		md.TokenId = claims.TokenId
		md.UserId = claims.UserId
		md.RoleId = claims.RoleId
		c.Request = c.Request.WithContext(metadata.WithRequestMetadata(ctx, md))
		md, _ = metadata.GetRequestMetadata(c.Request.Context())

		c.Next()
	}
}
