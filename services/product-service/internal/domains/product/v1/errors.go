package v1

import "errors"

var (
	ErrProductNotFound          = errors.New("product not found")
	ErrProductSlugAlreadyExists = errors.New("product slug already exists")
)
