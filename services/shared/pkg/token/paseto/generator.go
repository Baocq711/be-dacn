package paseto

import (
	"time"

	paseto "aidanwoods.dev/go-paseto"
	"github.com/Baocq711/be-dacn/shared/pkg/token"
	"github.com/google/uuid"
)

type GeneratorConfig struct {
	Issuer         string
	AccessTokenTTL time.Duration
	PrivateKeyHex  string
}

type Generator struct {
	issuer         string
	accessTokenTTL time.Duration
	privateKey     paseto.V4AsymmetricSecretKey
	publicKey      paseto.V4AsymmetricPublicKey
}

func NewGenerateTokenMaker(cfg GeneratorConfig) (token.Generator, error) {
	if cfg.Issuer == "" {
		return nil, token.ErrNewGenerator
	}
	if cfg.AccessTokenTTL <= 0 {
		return nil, token.ErrNewGenerator
	}
	if cfg.PrivateKeyHex == "" {
		return nil, token.ErrNewGenerator
	}

	privateKey, err := paseto.NewV4AsymmetricSecretKeyFromHex(cfg.PrivateKeyHex)
	if err != nil {
		return nil, token.ErrNewGenerator
	}

	return &Generator{
		issuer:         cfg.Issuer,
		accessTokenTTL: cfg.AccessTokenTTL,
		privateKey:     privateKey,
		publicKey:      privateKey.Public(),
	}, nil
}

func (m *Generator) GenerateAccessToken(params token.AccessTokenParams) (string, *token.AccessTokenClaims, error) {
	now := time.Now().UTC()
	exp := now.Add(m.accessTokenTTL)

	jti, err := uuid.NewV7()
	if err != nil {
		return "", nil, token.ErrCreateToken
	}

	accessToken := paseto.NewToken()
	accessToken.SetJti(jti.String())
	accessToken.SetIssuer(m.issuer)
	accessToken.SetIssuedAt(now)
	accessToken.SetNotBefore(now)
	accessToken.SetExpiration(exp)
	accessToken.SetSubject(params.UserId.String())
	accessToken.SetString("authId", params.AuthId.String())
	accessToken.SetString("roleId", params.RoleId.String())

	signed := accessToken.V4Sign(m.privateKey, nil)

	claims := &token.AccessTokenClaims{
		TokenId:   jti,
		Issuer:    m.issuer,
		IssuedAt:  now,
		ExpiresAt: exp,
		UserId:    params.UserId,
		AuthId:    params.AuthId,
		RoleId:    params.RoleId,
	}

	return signed, claims, nil
}
