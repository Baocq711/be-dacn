package http

import (
	"net/http"
	"strings"
)

// BadRequestError - 400
func (e *Error) BadRequestError(messages ...string) *Error {
	if len(messages) == 0 {
		messages = []string{"BadRequestError"}
	}
	return e.WithStatusCode(http.StatusBadRequest).WithMessage(strings.Join(messages, "; "))
}

// UnauthorizedError - 401
func (e *Error) UnauthorizedError(messages ...string) *Error {
	if len(messages) == 0 {
		messages = []string{"UnauthorizedError"}
	}
	return e.WithStatusCode(http.StatusUnauthorized).WithMessage(strings.Join(messages, "; "))
}

// ForbiddenError - 403
func (e *Error) ForbiddenError(messages ...string) *Error {
	if len(messages) == 0 {
		messages = []string{"ForbiddenError"}
	}
	return e.WithStatusCode(http.StatusForbidden).WithMessage(strings.Join(messages, "; "))
}

// NotFoundError - 404
func (e *Error) NotFoundError(messages ...string) *Error {
	if len(messages) == 0 {
		messages = []string{"NotFoundError"}
	}
	return e.WithStatusCode(http.StatusNotFound).WithMessage(strings.Join(messages, "; "))
}

// MethodNotAllowedError - 405
func (e *Error) MethodNotAllowedError(messages ...string) *Error {
	if len(messages) == 0 {
		messages = []string{"MethodNotAllowedError"}
	}
	return e.WithStatusCode(http.StatusMethodNotAllowed).WithMessage(strings.Join(messages, "; "))
}

// NotAcceptableError - 406
func (e *Error) NotAcceptableError(messages ...string) *Error {
	if len(messages) == 0 {
		messages = []string{"NotAcceptableError"}
	}
	return e.WithStatusCode(http.StatusNotAcceptable).WithMessage(strings.Join(messages, "; "))
}

// RequestTimeoutError - 408
func (e *Error) RequestTimeoutError(messages ...string) *Error {
	if len(messages) == 0 {
		messages = []string{"RequestTimeoutError"}
	}
	return e.WithStatusCode(http.StatusRequestTimeout).WithMessage(strings.Join(messages, "; "))
}

// ConflictError - 409
func (e *Error) ConflictError(messages ...string) *Error {
	if len(messages) == 0 {
		messages = []string{"ConflictError"}
	}
	return e.WithStatusCode(http.StatusConflict).WithMessage(strings.Join(messages, "; "))
}

// GoneError - 410
func (e *Error) GoneError(messages ...string) *Error {
	if len(messages) == 0 {
		messages = []string{"GoneError"}
	}
	return e.WithStatusCode(http.StatusGone).WithMessage(strings.Join(messages, "; "))
}

// PayloadTooLargeError - 413
func (e *Error) PayloadTooLargeError(messages ...string) *Error {
	if len(messages) == 0 {
		messages = []string{"PayloadTooLargeError"}
	}
	return e.WithStatusCode(http.StatusRequestEntityTooLarge).WithMessage(strings.Join(messages, "; "))
}

// UnsupportedMediaTypeError - 415
func (e *Error) UnsupportedMediaTypeError(messages ...string) *Error {
	if len(messages) == 0 {
		messages = []string{"UnsupportedMediaTypeError"}
	}
	return e.WithStatusCode(http.StatusUnsupportedMediaType).WithMessage(strings.Join(messages, "; "))
}

// UnprocessableEntityError - 422
func (e *Error) UnprocessableEntityError(messages ...string) *Error {
	if len(messages) == 0 {
		messages = []string{"UnprocessableEntityError"}
	}
	return e.WithStatusCode(http.StatusUnprocessableEntity).WithMessage(strings.Join(messages, "; "))
}

// TooManyRequestsError - 429
func (e *Error) TooManyRequestsError(messages ...string) *Error {
	if len(messages) == 0 {
		messages = []string{"TooManyRequestsError"}
	}
	return e.WithStatusCode(http.StatusTooManyRequests).WithMessage(strings.Join(messages, "; "))
}

// InternalServerError - 500
func (e *Error) InternalServerError(messages ...string) *Error {
	if len(messages) == 0 {
		messages = []string{"InternalServerError"}
	}
	return e.WithStatusCode(http.StatusInternalServerError).WithMessage(strings.Join(messages, "; ")).AsError()
}

// NotImplementedError - 501
func (e *Error) NotImplementedError(messages ...string) *Error {
	if len(messages) == 0 {
		messages = []string{"NotImplementedError"}
	}
	return e.WithStatusCode(http.StatusNotImplemented).WithMessage(strings.Join(messages, "; "))
}

// BadGatewayError - 502
func (e *Error) BadGatewayError(messages ...string) *Error {
	if len(messages) == 0 {
		messages = []string{"BadGatewayError"}
	}
	return e.WithStatusCode(http.StatusBadGateway).WithMessage(strings.Join(messages, "; "))
}

// ServiceUnavailableError - 503
func (e *Error) ServiceUnavailableError(messages ...string) *Error {
	if len(messages) == 0 {
		messages = []string{"ServiceUnavailableError"}
	}
	return e.WithStatusCode(http.StatusServiceUnavailable).WithMessage(strings.Join(messages, "; "))
}

// GatewayTimeoutError - 504
func (e *Error) GatewayTimeoutError(messages ...string) *Error {
	if len(messages) == 0 {
		messages = []string{"GatewayTimeoutError"}
	}
	return e.WithStatusCode(http.StatusGatewayTimeout).WithMessage(strings.Join(messages, "; "))
}
