package token

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidToken = errors.New("Invalid token")
	ErrCreateToken  = errors.New("Cannot create token")

	ErrNewGenerator = errors.New("Cannot create token generator")
	ErrNewVerifier  = errors.New("Cannot create token verifier")
)

type Generator interface {
	GenerateAccessToken(params AccessTokenParams) (token string, claims *AccessTokenClaims, err error)
}

type Verifier interface {
	VerifyAccessToken(token string) (*AccessTokenClaims, error)
}

type AccessTokenParams struct {
	UserId uuid.UUID
	AuthId uuid.UUID
	RoleId uuid.UUID
}

type AccessTokenClaims struct {
	TokenId   uuid.UUID `json:"jti"`
	Issuer    string    `json:"iss"`
	IssuedAt  time.Time `json:"iat"`
	ExpiresAt time.Time `json:"exp"`
	UserId    uuid.UUID `json:"sub"`
	AuthId    uuid.UUID `json:"authId"`
	RoleId    uuid.UUID `json:"roleId"`
}
