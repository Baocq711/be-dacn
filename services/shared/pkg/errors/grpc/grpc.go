package grpc

import (
	"google.golang.org/grpc/codes"
)

// InvalidArgument - INVALId_ARGUMENT (400 Bad Request)
func (e *Error) InvalidArgument(messages ...string) *Error {
	return e.WithGRPCCode(codes.InvalidArgument).WithPublicMessages(messages...)
}

// Unauthenticated - UNAUTHENTICATED (401 Unauthorized)
func (e *Error) Unauthenticated(messages ...string) *Error {
	return e.WithGRPCCode(codes.Unauthenticated).WithPublicMessages(messages...)
}

// PermissionDenied - PERMISSION_DENIED (403 Forbidden)
func (e *Error) PermissionDenied(messages ...string) *Error {
	return e.WithGRPCCode(codes.PermissionDenied).WithPublicMessages(messages...)
}

// NotFound - NOT_FOUND (404 Not Found)
func (e *Error) NotFound(messages ...string) *Error {
	return e.WithGRPCCode(codes.NotFound).WithPublicMessages(messages...)
}

// AlreadyExists - ALREADY_EXISTS (409 Conflict)
func (e *Error) AlreadyExists(messages ...string) *Error {
	return e.WithGRPCCode(codes.AlreadyExists).WithPublicMessages(messages...)
}

// ResourceExhausted - RESOURCE_EXHAUSTED (429 Too Many Requests)
func (e *Error) ResourceExhausted(messages ...string) *Error {
	return e.WithGRPCCode(codes.ResourceExhausted).WithPublicMessages(messages...)
}

// FailedPrecondition - FAILED_PRECONDITION
func (e *Error) FailedPrecondition(messages ...string) *Error {
	return e.WithGRPCCode(codes.FailedPrecondition).WithPublicMessages(messages...)
}

// Aborted - ABORTED
func (e *Error) Aborted(messages ...string) *Error {
	return e.WithGRPCCode(codes.Aborted).WithPublicMessages(messages...)
}

// OutOfRange - OUT_OF_RANGE
func (e *Error) OutOfRange(messages ...string) *Error {
	return e.WithGRPCCode(codes.OutOfRange).WithPublicMessages(messages...)
}

// Unimplemented - UNIMPLEMENTED (501 Not Implemented)
func (e *Error) Unimplemented(messages ...string) *Error {
	return e.WithGRPCCode(codes.Unimplemented).WithPublicMessages(messages...)
}

// Internal - INTERNAL (500 Internal Server Error)
func (e *Error) Internal(messages ...string) *Error {
	return e.WithGRPCCode(codes.Internal).WithPublicMessages(messages...).AsError()
}

// Unavailable - UNAVAILABLE (503 Service Unavailable)
func (e *Error) Unavailable(messages ...string) *Error {
	return e.WithGRPCCode(codes.Unavailable).WithPublicMessages(messages...)
}

// DataLoss - DATA_LOSS
func (e *Error) DataLoss(messages ...string) *Error {
	return e.WithGRPCCode(codes.DataLoss).WithPublicMessages(messages...)
}

// DeadlineExceeded - DEADLINE_EXCEEDED (408 Request Timeout)
func (e *Error) DeadlineExceeded(messages ...string) *Error {
	return e.WithGRPCCode(codes.DeadlineExceeded).WithPublicMessages(messages...)
}

// Canceled - CANCELED
func (e *Error) Canceled(messages ...string) *Error {
	return e.WithGRPCCode(codes.Canceled).WithPublicMessages(messages...)
}

// Unknown - UNKNOWN
func (e *Error) Unknown(messages ...string) *Error {
	return e.WithGRPCCode(codes.Unknown).WithPublicMessages(messages...)
}
