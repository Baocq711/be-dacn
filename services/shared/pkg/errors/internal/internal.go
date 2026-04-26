package internal

import "errors"

var (
	ErrGenerateJWT error = errors.New("Failed to generate JWT token")
)
