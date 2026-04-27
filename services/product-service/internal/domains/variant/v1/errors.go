package v1

import "errors"

var (
	ErrVariantNotFound         = errors.New("variant not found")
	ErrVariantSkuAlreadyExists = errors.New("variant sku already exists")
)
