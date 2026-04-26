package logger

import (
	"log/slog"
	"time"

	"github.com/google/uuid"
)

const (
	FieldTime           = "time"
	FieldLevel          = "level"
	FieldMsg            = "msg"
	FieldService        = "service"
	FieldEnv            = "env"
	FieldComponent      = "component"
	FieldUserId         = "user_id"
	FieldIP             = "ip"
	FieldUserAgent      = "user_agent"
	FieldCorrelationId  = "correlation_id"
	FieldTokenId        = "token_id"
	FieldAcceptLanguage = "accept_language"
	FieldGRPCMethod     = "grpc_method"
	FieldCaller         = "caller"
	FieldError          = "error"
	FieldRequestId      = "request_id"
)

func String(key, value string) slog.Attr {
	return slog.String(key, value)
}

func Err(err error) slog.Attr {
	return slog.String(FieldError, err.Error())
}

func Any(key string, value any) slog.Attr {
	return slog.Any(key, value)
}

func Int(key string, value int) slog.Attr {
	return slog.Int(key, value)
}

func Attr[T any](key string, value T) slog.Attr {
	switch v := any(value).(type) {
	case string:
		return slog.String(key, v)
	case error:
		return slog.String(key, v.Error())
	case int:
		return slog.Int(key, v)
	case int64:
		return slog.Int64(key, v)
	case time.Time:
		return slog.Time(key, v)
	case time.Duration:
		return slog.Duration(key, v)
	case uuid.UUID:
		return slog.String(key, v.String())
	case *uuid.UUID:
		if v == nil {
			return slog.String(key, uuid.Nil.String())
		}
		return slog.String(key, v.String())
	default:
		return slog.Any(key, value)
	}
}
