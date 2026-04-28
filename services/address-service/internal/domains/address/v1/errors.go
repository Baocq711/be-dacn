package v1

import "errors"

var (
	ErrAddressNotFound                = errors.New("address not found")
	ErrInvalidAddressLocation         = errors.New("invalid address location")
	ErrDefaultAddressConflict         = errors.New("default address conflict")
	ErrProviderLocationCodeNotFound   = errors.New("provider location code not found")
	ErrNoFieldsToUpdate               = errors.New("no fields to update")
	ErrUnauthenticatedRequestMetadata = errors.New("unauthenticated request metadata")
)
