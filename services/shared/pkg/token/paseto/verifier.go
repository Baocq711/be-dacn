package paseto

import (
	"encoding/json"

	paseto "aidanwoods.dev/go-paseto"
	"github.com/Baocq711/be-dacn/shared/pkg/token"
)

type VerifierConfig struct {
	Issuer       string
	PublicKeyHex string
}

type Verifier struct {
	issuer    string
	publicKey paseto.V4AsymmetricPublicKey
}

func NewVerifier(cfg VerifierConfig) (*Verifier, error) {
	if cfg.Issuer == "" || cfg.PublicKeyHex == "" {
		return nil, token.ErrNewVerifier
	}

	publicKey, err := paseto.NewV4AsymmetricPublicKeyFromHex(cfg.PublicKeyHex)
	if err != nil {
		return nil, token.ErrNewVerifier
	}

	return &Verifier{
		issuer:    cfg.Issuer,
		publicKey: publicKey,
	}, nil
}

func (m *Verifier) VerifyAccessToken(rawToken string) (*token.AccessTokenClaims, error) {
	parser := paseto.NewParserForValidNow()
	parser.AddRule(paseto.IssuedBy(m.issuer))

	parsed, err := parser.ParseV4Public(m.publicKey, rawToken, nil)
	if err != nil {
		return nil, token.ErrInvalidToken
	}

	var claims token.AccessTokenClaims
	if err := json.Unmarshal(parsed.ClaimsJSON(), &claims); err != nil {
		return nil, token.ErrInvalidToken
	}

	return &claims, nil
}
