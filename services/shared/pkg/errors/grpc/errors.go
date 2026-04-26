package grpc

import (
	"log/slog"
	"strings"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type FieldViolation struct {
	Field       string
	Description string
}

type Error struct {
	component       string
	root            error
	code            codes.Code
	message         string
	fieldViolations []FieldViolation
	loggerMessage   string
	logLevel        slog.Level
}

func New() *Error {
	return &Error{
		code:     codes.Internal,
		logLevel: slog.LevelError,
	}
}

func (e *Error) Error() string {
	var builder strings.Builder
	builder.Grow(128)
	builder.WriteString("[gRPC Code: ")
	builder.WriteString(e.code.String())
	builder.WriteString("] ")

	if e.loggerMessage != "" {
		builder.WriteString(e.loggerMessage)
	} else if e.message != "" {
		builder.WriteString(e.message)
	} else {
		builder.WriteString("grpc error")
	}

	if e.root != nil {
		builder.WriteString(": ")
		builder.WriteString(e.root.Error())
	}

	return builder.String()
}

func (e *Error) Unwrap() error {
	return e.root
}

func (e *Error) GRPCCode() codes.Code {
	return e.code
}

func (e *Error) GRPCStatus() *status.Status {
	mainMessage := e.message
	if mainMessage == "" && len(e.fieldViolations) > 0 {
		mainMessage = "Dữ liệu không hợp lệ"
	}

	st := status.New(e.code, mainMessage)

	if len(e.fieldViolations) == 0 {
		return st
	}

	br := &errdetails.BadRequest{
		FieldViolations: make([]*errdetails.BadRequest_FieldViolation, 0, len(e.fieldViolations)),
	}

	for _, violation := range e.fieldViolations {
		br.FieldViolations = append(br.FieldViolations, &errdetails.BadRequest_FieldViolation{
			Field:       violation.Field,
			Description: violation.Description,
		})
	}

	stWithDetails, err := st.WithDetails(br)
	if err != nil {
		return st
	}

	return stWithDetails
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

func (e *Error) WithErr(root error) *Error {
	if root == nil {
		return e
	}
	return e.With(func(err *Error) {
		err.root = root
	})
}

func (e *Error) WithGRPCCode(code codes.Code) *Error {
	return e.With(func(err *Error) {
		err.code = code
	})
}

func (e *Error) WithPublicMessage(msg string) *Error {
	if msg == "" {
		return e
	}
	return e.With(func(err *Error) {
		err.message = msg
	})
}

// Giữ lại để tương thích nếu code cũ đang gọi WithPublicMessages.
// Vì message giờ là string, hàm này sẽ join thành 1 chuỗi duy nhất.
func (e *Error) WithPublicMessages(msgs ...string) *Error {
	filtered := make([]string, 0, len(msgs))
	for _, msg := range msgs {
		if msg != "" {
			filtered = append(filtered, msg)
		}
	}
	if len(filtered) == 0 {
		return e
	}

	return e.With(func(err *Error) {
		err.message = strings.Join(filtered, "; ")
	})
}

func (e *Error) WithFieldViolation(field, description string) *Error {
	if field == "" && description == "" {
		return e
	}
	return e.With(func(err *Error) {
		err.fieldViolations = append(err.fieldViolations, FieldViolation{
			Field:       field,
			Description: description,
		})
	})
}

func (e *Error) WithFieldViolations(violations ...FieldViolation) *Error {
	if len(violations) == 0 {
		return e
	}

	return e.With(func(err *Error) {
		newViolations := make([]FieldViolation, len(err.fieldViolations), len(err.fieldViolations)+len(violations))
		copy(newViolations, err.fieldViolations)
		err.fieldViolations = append(newViolations, violations...)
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

func (e *Error) Message() string {
	return e.message
}

func (e *Error) FieldViolations() []FieldViolation {
	if len(e.fieldViolations) == 0 {
		return nil
	}

	out := make([]FieldViolation, len(e.fieldViolations))
	copy(out, e.fieldViolations)
	return out
}

func (e *Error) NeedToLog() bool {
	return e.IsInternal() || e.loggerMessage != ""
}

func (e *Error) IsInternal() bool {
	return e.code == codes.Internal
}

func (e *Error) AsDebug() *Error { return e.WithLogLevel(slog.LevelDebug) }
func (e *Error) AsInfo() *Error  { return e.WithLogLevel(slog.LevelInfo) }
func (e *Error) AsWarn() *Error  { return e.WithLogLevel(slog.LevelWarn) }
func (e *Error) AsError() *Error { return e.WithLogLevel(slog.LevelError) }

func (e *Error) clone() *Error {
	clone := *e

	if len(e.fieldViolations) > 0 {
		clone.fieldViolations = make([]FieldViolation, len(e.fieldViolations))
		copy(clone.fieldViolations, e.fieldViolations)
	}

	return &clone
}
