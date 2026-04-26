package constants

const (
	RefreshTokenCookie string = "refresh_token"
	RefreshTokenMaxAge int    = 7 * 24 * 60 * 60
	RefreshTokenPath   string = "/api/v1/auth"
	AccessTokenCookie  string = "access_token"
	AccessTokenMaxAge  int    = 15 * 60
)
