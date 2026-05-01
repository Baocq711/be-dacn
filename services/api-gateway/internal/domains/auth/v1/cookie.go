package v1

import (
	"net/http"
	"time"

	"github.com/Baocq711/be-dacn/api-gateway/pkg/constants"
	"github.com/gin-gonic/gin"
)

func (h *handler) SetRefreshToken(c *gin.Context, token string, expiresAt time.Time) {
	cookie := &http.Cookie{
		Name:    constants.RefreshTokenCookie,
		Value:   token,
		Expires: expiresAt,
		Path:    constants.RefreshTokenPath,
		// Domain:   h.env.CookieDomain,
		Secure:   h.env.CookieSecure,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
	http.SetCookie(c.Writer, cookie)
}

func (h *handler) ClearRefreshToken(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	// c.SetCookie(constants.RefreshTokenCookie, "", -1, constants.RefreshTokenPath, h.env.CookieDomain, h.env.CookieSecure, true)
	c.SetCookie(constants.RefreshTokenCookie, "", -1, constants.RefreshTokenPath, "", h.env.CookieSecure, true)
}

func (h *handler) SetAccessToken(c *gin.Context, token string, expiresAt time.Time) {
	cookie := &http.Cookie{
		Name:     constants.AccessTokenCookie,
		Value:    token,
		Expires:  expiresAt,
		Path:     "/",
		Secure:   h.env.CookieSecure,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
	http.SetCookie(c.Writer, cookie)
}

func (h *handler) ClearAccessToken(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	// c.SetCookie(constants.AccessTokenCookie, "", -1, "/", h.env.CookieDomain, h.env.CookieSecure, true)
	c.SetCookie(constants.AccessTokenCookie, "", -1, "/", "", h.env.CookieSecure, true)
}
