package logger

import (
	"log/slog"
)

type AttrProvider interface {
	LogAttrs() []slog.Attr
}
