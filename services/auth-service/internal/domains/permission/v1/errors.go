package v1

import "errors"

var (
	ErrPermissionNotFound          = errors.New("permission not found")
	ErrPermissionCodeAlreadyExists = errors.New("permission code already exists")
	ErrSystemPermissionProtected   = errors.New("system permission is protected")
)
