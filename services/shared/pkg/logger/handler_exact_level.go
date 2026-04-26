package logger

import (
	"context"
	"log/slog"
)

type exactLevelHandler struct {
	minLevel slog.Level
	exact    slog.Level
	delegate slog.Handler
}

func newExactLevelHandler(minLevel, exact slog.Level, delegate slog.Handler) slog.Handler {
	return &exactLevelHandler{
		minLevel: minLevel,
		exact:    exact,
		delegate: delegate,
	}
}

func (h *exactLevelHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return level >= h.minLevel && level == h.exact && h.delegate.Enabled(ctx, level)
}

func (h *exactLevelHandler) Handle(ctx context.Context, record slog.Record) error {
	if record.Level < h.minLevel || record.Level != h.exact {
		return nil
	}
	return h.delegate.Handle(ctx, record)
}

func (h *exactLevelHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &exactLevelHandler{
		minLevel: h.minLevel,
		exact:    h.exact,
		delegate: h.delegate.WithAttrs(attrs),
	}
}

func (h *exactLevelHandler) WithGroup(name string) slog.Handler {
	return &exactLevelHandler{
		minLevel: h.minLevel,
		exact:    h.exact,
		delegate: h.delegate.WithGroup(name),
	}
}
