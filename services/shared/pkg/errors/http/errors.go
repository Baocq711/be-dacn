package http

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"
)

type ErrorDetail struct {
	Field map[string][]string `json:"field,omitempty"`
}

type Error struct {
	StatusCode  int          `json:"statusCode"`
	Message     string       `json:"message,omitempty"`
	ErrorDetail *ErrorDetail `json:"error,omitempty"`

	component     string     `json:"-"`
	root          error      `json:"-"`
	loggerMessage string     `json:"-"`
	logLevel      slog.Level `json:"-"`
}

func (e *Error) Error() string {
	var builder strings.Builder
	builder.Grow(128)
	builder.WriteString("[HTTP Code: ")
	builder.WriteString(strconv.Itoa(e.StatusCode))
	builder.WriteString("] ")
	builder.WriteString(e.loggerMessage)

	if e.root != nil {
		builder.WriteString(": ")
		builder.WriteString(e.root.Error())
	}
	return builder.String()
}

func New() *Error {
	return &Error{
		StatusCode: http.StatusInternalServerError,
	}
}

func (e *Error) Unwrap() error {
	return e.root
}

type ErrorOption func(*Error)

func (e *Error) With(opts ...ErrorOption) *Error {
	if e == nil {
		return New().With(opts...)
	}
	if len(opts) == 0 {
		return e
	}

	clone := e.clone()
	for _, opt := range opts {
		opt(clone)
	}
	return clone
}

func (e *Error) WithComponent(component string) *Error {
	if component == "" {
		return e
	}
	return e.With(func(err *Error) {
		err.component = component
	})
}

func (e *Error) WithErr(err error) *Error {
	if err == nil {
		return e
	}
	return e.With(func(e *Error) {
		e.root = err
	})
}

func (e *Error) WithStatusCode(code int) *Error {
	if code == 0 {
		return e
	}
	return e.With(func(err *Error) {
		err.StatusCode = code
	})
}

func (e *Error) WithLoggerMessage(msg string) *Error {
	if msg == "" {
		return e
	}
	return e.With(func(err *Error) {
		err.loggerMessage = msg
	})
}

func (e *Error) WithLogLevel(level slog.Level) *Error {
	return e.With(func(err *Error) {
		err.logLevel = level
	})
}

func (e *Error) WithMessage(messages string) *Error {
	if len(messages) == 0 {
		return e
	}
	return e.With(func(err *Error) {
		err.Message = messages
	})
}

func (e *Error) WithErrorDetail(ed ErrorDetail) *Error {
	if len(ed.Field) == 0 {
		return e
	}

	return e.With(func(err *Error) {
		newEd := ed.clone()
		err.ErrorDetail = &newEd
	})
}

func (e *Error) WithDetails(details ErrorDetail) *Error {
	if len(details.Field) == 0 {
		return e
	}
	return e.With(func(err *Error) {
		if err.ErrorDetail == nil {
			err.ErrorDetail = &ErrorDetail{}
		}
		if err.ErrorDetail.Field == nil {
			err.ErrorDetail.Field = make(map[string][]string)
		}
		for k, v := range details.Field {
			err.ErrorDetail.Field[k] = append(err.ErrorDetail.Field[k], v...)
		}
	})
}

func (e *Error) AsDebug() *Error { return e.WithLogLevel(slog.LevelDebug) }
func (e *Error) AsInfo() *Error  { return e.WithLogLevel(slog.LevelInfo) }
func (e *Error) AsWarn() *Error  { return e.WithLogLevel(slog.LevelWarn) }
func (e *Error) AsError() *Error { return e.WithLogLevel(slog.LevelError) }
func (e *Error) GetLogLevel() string {
	if e == nil {
		return slog.LevelInfo.String()
	}
	return e.logLevel.String()
}

func (e *Error) clone() *Error {
	if e == nil {
		return nil
	}
	clone := &Error{
		StatusCode:    e.StatusCode,
		Message:       e.Message,
		component:     e.component,
		root:          e.root,
		loggerMessage: e.loggerMessage,
		logLevel:      e.logLevel,
	}
	if e.ErrorDetail != nil {
		clone.ErrorDetail = &ErrorDetail{}
		*clone.ErrorDetail = e.ErrorDetail.clone()
	}
	return clone
}

func (ed *ErrorDetail) clone() ErrorDetail {
	clone := ErrorDetail{}
	if ed.Field != nil {
		clone.Field = make(map[string][]string, len(ed.Field))
		for k, v := range ed.Field {
			if v == nil {
				clone.Field[k] = nil
				continue
			}
			newV := make([]string, len(v))
			copy(newV, v)
			clone.Field[k] = newV
		}
	}
	return clone
}
