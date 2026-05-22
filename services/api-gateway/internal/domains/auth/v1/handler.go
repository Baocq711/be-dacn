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
	ForgotPassword(c *gin.Context)
	ResetPassword(c *gin.Context)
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
	body, err := validate.JSON[SignInBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &SignInRequest{
		Body: *body,
	}

	res, err := h.service.SignIn(c.Request.Context(), h.mapper.ToSignInInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	h.SetAccessToken(c, res.AccessToken, res.AccessTokenExpiresAt)
	h.SetRefreshToken(c, res.RefreshToken, res.RefreshTokenExpiresAt)

	response.Ok(c, h.mapper.ToSignInResponse(res), "Đăng nhập thành công")
}

func (h *handler) SignUp(c *gin.Context) {
	body, err := validate.JSON[SignUpBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &SignUpRequest{
		Body: *body,
	}

	if err := h.service.SignUp(c.Request.Context(), h.mapper.ToSignUpInput(req)); err != nil {
		c.Error(err)
		return
	}

	response.Created(c, nil, "Đăng ký thành công")
}

func (h *handler) SendSignUpOtp(c *gin.Context) {
	body, err := validate.JSON[SendSignUpOtpBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &SendSignUpOtpRequest{
		Body: *body,
	}

	if err := h.service.SendSignUpOtp(c.Request.Context(), h.mapper.ToSendSignUpOtpInput(req)); err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}

func (h *handler) ForgotPassword(c *gin.Context) {
	body, err := validate.JSON[ForgotPasswordBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &ForgotPasswordRequest{
		Body: *body,
	}

	if err := h.service.ForgotPassword(c.Request.Context(), h.mapper.ToForgotPasswordInput(req)); err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}

func (h *handler) ResetPassword(c *gin.Context) {
	body, err := validate.JSON[ResetPasswordBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &ResetPasswordRequest{
		Body: *body,
	}

	if err := h.service.ResetPassword(c.Request.Context(), h.mapper.ToResetPasswordInput(req)); err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}

func (h *handler) SignOut(c *gin.Context) {
	req, err := h.refreshTokenCookieRequest(c)
	if err != nil {
		c.Error(err)
		return
	}

	signOutReq := &SignOutRequest{
		Cookie: SignOutCookie{
			RefreshTokenId: req.Cookie.RefreshTokenId,
		},
	}

	if err := h.service.SignOut(c.Request.Context(), h.mapper.ToSignOutInput(signOutReq)); err != nil {
		c.Error(err)
		return
	}

	h.ClearAccessToken(c)
	h.ClearRefreshToken(c)

	response.NoContent(c)
}

func (h *handler) RefreshToken(c *gin.Context) {
	req, err := h.refreshTokenCookieRequest(c)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.RefreshToken(c.Request.Context(), h.mapper.ToRefreshTokenInput(req))
	if err != nil {
		h.ClearAccessToken(c)
		h.ClearRefreshToken(c)
		c.Error(err)
		return
	}

	h.SetAccessToken(c, res.AccessToken, res.AccessTokenExpiresAt)
	h.SetRefreshToken(c, res.RefreshToken, res.RefreshTokenExpiresAt)

	response.Ok(c, h.mapper.ToRefreshTokenResponse(res), "Làm mới token thành công")
}

func (h *handler) ChangePassword(c *gin.Context) {
	body, err := validate.JSON[ChangePasswordBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &ChangePasswordRequest{
		Body: *body,
	}

	if err := h.service.ChangePassword(c.Request.Context(), h.mapper.ToChangePasswordInput(req)); err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}

func (h *handler) StartGoogleLogin(c *gin.Context) {
	query, err := validate.Query[GetGoogleAuthUrlQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	if query.RedirectUri == "" {
		query.RedirectUri = h.env.FrontendUrl
	}

	req := &GetGoogleAuthUrlRequest{
		Query: *query,
	}

	res, err := h.service.GetGoogleAuthUrl(c.Request.Context(), h.mapper.ToGetGoogleAuthUrlInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	c.Redirect(http.StatusFound, res.AuthUrl)
}

func (h *handler) GoogleCallback(c *gin.Context) {
	query, err := validate.Query[GoogleCallbackQuery](c, h.validation)
	if err != nil {
		h.redirectWithError(c, h.env.FrontendUrl, "invalid_callback")
		return
	}

	if query.Error != "" {
		h.redirectWithError(c, h.env.FrontendUrl, query.Error)
		return
	}

	if query.Code == "" || query.State == "" {
		h.redirectWithError(c, h.env.FrontendUrl, "missing_code_or_state")
		return
	}

	req := &GoogleCallbackRequest{
		Query: *query,
	}

	res, err := h.service.GoogleCallback(c.Request.Context(), h.mapper.ToGoogleCallbackInput(req))
	if err != nil {
		h.redirectWithError(c, h.env.FrontendUrl, "google_callback_failed")
		return
	}

	h.SetAccessToken(c, res.AccessToken, res.AccessTokenExpiresAt)
	h.SetRefreshToken(c, res.RefreshToken, res.RefreshTokenExpiresAt)

	redirectUri := res.RedirectUri
	if redirectUri == "" {
		redirectUri = h.env.FrontendUrl
	}

	c.Redirect(http.StatusFound, redirectUri)
}

func (h *handler) refreshTokenCookieRequest(c *gin.Context) (*RefreshTokenRequest, error) {
	refreshTokenId, err := h.readRefreshTokenIdFromCookie(c)
	if err != nil {
		return nil, err
	}

	return &RefreshTokenRequest{
		Cookie: RefreshTokenCookie{
			RefreshTokenId: refreshTokenId,
		},
	}, nil
}

func (h *handler) readRefreshTokenIdFromCookie(c *gin.Context) (string, error) {
	refreshTokenId, err := c.Cookie(constants.RefreshTokenCookie)
	if err != nil || refreshTokenId == "" {
		return "", httperrors.New().UnauthorizedError("Refresh token không hợp lệ")
	}

	return refreshTokenId, nil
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
