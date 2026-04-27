package v1

import "errors"

var (
	ErrTagNotFound          = errors.New("tag not found")
	ErrTagSlugAlreadyExists = errors.New("tag slug already exists")
)
