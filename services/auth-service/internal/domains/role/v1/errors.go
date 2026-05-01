package v1

import "errors"

var (
	ErrRoleNotFound            = errors.New("role not found")
	ErrRoleCodeAlreadyExists   = errors.New("role code already exists")
	ErrRoleInUse               = errors.New("role is being used")
	ErrSystemRoleProtected     = errors.New("system role is protected")
	ErrUserNotFound            = errors.New("user not found")
	ErrLastSuperAdminProtected = errors.New("last super admin is protected")
)
