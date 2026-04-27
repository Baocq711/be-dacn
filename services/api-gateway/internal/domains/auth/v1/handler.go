package v1

import (
	"net/http"
	"net/url"

	"github.com/Baocq711/be-dacn/api-gateway/config"
	"github.com/Baocq711/be-dacn/api-gateway/pkg/constants"
	httperrors "github.com/Baocq711/be-dacn/shared/pkg/errors/http"
	"github.com/Baocq711/be-dacn/shared/pkg/http/response"
	"github.com/Baocq711/be-dacn/shared/pkg/http/validate"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/gin-gonic/gin"
)

type Handler interface {
	SignIn(c *gin.Context)
	SignUp(c *gin.Context)
	SendSignUpOtp(c *gin.Context)
	SignOut(c *gin.Context)
	RefreshToken(c *gin.Context)
	ChangePassword(c *gin.Context)
	StartGoogleLogin(c *gin.Context)
	GoogleCallback(c *gin.Context)
}

type handler struct {
	service Service

	env        *config.Env
	mapper     HandlerMapper
	validation *validation.Validation
}

type HandlerDeps struct {
	Service Service

	Env        *config.Env
	Mapper     HandlerMapper
	Validation *validation.Validation
}

func NewHandler(deps HandlerDeps) Handler {
	return &handler{
		service: deps.Service,

		env:        deps.Env,
		mapper:     deps.Mapper,
		validation: deps.Validation,
	}
}

func (h *handler) SignIn(c *gin.Context) {
	req, err := validate.JSON[SignInRequest](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	input := h.mapper.ToSignInInput(req)

	res, err := h.service.SignIn(c.Request.Context(), input)
	if err != nil {
		c.Error(err)
		return
	}

	h.SetAccessToken(c, res.AccessToken, res.AccessTokenExpiresAt)
	h.SetRefreshToken(c, res.RefreshToken, res.RefreshTokenExpiresAt)

	response.Ok(c, h.mapper.ToSignInResponse(res), "Đăng nhập thành công")
}

func (h *handler) SignUp(c *gin.Context) {
	req, err := validate.JSON[SignUpRequest](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	input := h.mapper.ToSignUpInput(req)

	if err := h.service.SignUp(c.Request.Context(), input); err != nil {
		c.Error(err)
		return
	}

	response.Created(c, nil, "Đăng ký thành công")
}

func (h *handler) SendSignUpOtp(c *gin.Context) {
	req, err := validate.JSON[SendSignUpOtpRequest](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	input := h.mapper.ToSendSignUpOtpInput(req)

	if err := h.service.SendSignUpOtp(c.Request.Context(), input); err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, nil, "Gửi Otp thành công")
}

func (h *handler) SignOut(c *gin.Context) {
	refreshToken, err := c.Cookie(constants.RefreshTokenCookie)
	if err != nil || refreshToken == "" {
		c.Error(httperrors.New().BadRequestError("Refresh token không tồn tại trong cookie").AsWarn())
		return
	}

	input := &SignOutInput{
		RefreshTokenId: refreshToken,
	}
	if err := h.service.SignOut(c.Request.Context(), input); err != nil {
		c.Error(err)
		return
	}

	h.ClearAccessToken(c)
	h.ClearRefreshToken(c)

	response.NoContent(c)
}

func (h *handler) RefreshToken(c *gin.Context) {
	refreshToken, err := c.Cookie(constants.RefreshTokenCookie)
	if err != nil || refreshToken == "" {
		c.Error(httperrors.New().BadRequestError("Refresh token không tồn tại trong cookie").AsWarn())
		return
	}

	res, err := h.service.RefreshToken(c.Request.Context(), &RefreshTokenInput{RefreshTokenId: refreshToken})
	if err != nil {
		c.Error(err)
		return
	}

	h.SetAccessToken(c, res.AccessToken, res.AccessTokenExpiresAt)
	h.SetRefreshToken(c, res.RefreshToken, res.RefreshTokenExpiresAt)

	response.Ok(c, h.mapper.ToRefreshTokenResponse(res), "Làm mới token thành công")
}

func (h *handler) ChangePassword(c *gin.Context) {
	req, err := validate.JSON[ChangePasswordRequest](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	input := h.mapper.ToChangePasswordInput(req)

	if err := h.service.ChangePassword(c.Request.Context(), input); err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}

func (h *handler) StartGoogleLogin(c *gin.Context) {
	req, err := validate.Query[GetGoogleAuthUrlRequest](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	input := h.mapper.ToGetGoogleAuthUrlInput(req)

	res, err := h.service.GetGoogleAuthUrl(c.Request.Context(), input)
	if err != nil {
		c.Error(err)
		return
	}

	c.Redirect(http.StatusFound, res.AuthUrl)
}

func (h *handler) GoogleCallback(c *gin.Context) {
	req, err := validate.Query[GoogleCallbackRequest](c, h.validation)
	if err != nil {
		h.redirectWithError(c, h.env.FrontendURL, "invalid_request")
		return
	}

	if req.Error != "" {
		h.redirectWithError(c, h.env.FrontendURL, req.Error)
		return
	}
	if req.Code == "" || req.State == "" {
		h.redirectWithError(c, h.env.FrontendURL, "invalid_request")
		return
	}

	res, err := h.service.GoogleCallback(c.Request.Context(), h.mapper.ToGoogleCallbackInput(req))
	if err != nil {
		h.redirectWithError(c, h.env.FrontendURL, "google_auth_failed")
		return
	}

	h.SetAccessToken(c, res.AccessToken, res.AccessTokenExpiresAt)
	h.SetRefreshToken(c, res.RefreshToken, res.RefreshTokenExpiresAt)

	redirectURL := res.RedirectUri
	if redirectURL == "" {
		redirectURL = h.env.FrontendURL
	}
	c.Redirect(http.StatusFound, redirectURL)
}

func (h *handler) redirectWithError(c *gin.Context, base, code string) {
	u, err := url.Parse(base)
	if err != nil || base == "" {
		c.Redirect(http.StatusFound, base)
		return
	}
	q := u.Query()
	q.Set("error", code)
	u.RawQuery = q.Encode()
	c.Redirect(http.StatusFound, u.String())
}
