package logger

import (
	"context"
	"log/slog"
)

type multiHandler struct {
	handlers []slog.Handler
}

func newMultiHandler(handlers ...slog.Handler) slog.Handler {
	return &multiHandler{handlers: handlers}
}

func (h *multiHandler) Enabled(ctx context.Context, level slog.Level) bool {
	for _, handler := range h.handlers {
		if handler.Enabled(ctx, level) {
			return true
		}
	}
	return false
}

func (h *multiHandler) Handle(ctx context.Context, record slog.Record) error {
	for _, handler := range h.handlers {
		if handler.Enabled(ctx, record.Level) {
			if err := handler.Handle(ctx, record.Clone()); err != nil {
				return err
			}
		}
	}
	return nil
}

func (h *multiHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	cloned := make([]slog.Handler, 0, len(h.handlers))
	for _, handler := range h.handlers {
		cloned = append(cloned, handler.WithAttrs(attrs))
	}
	return &multiHandler{handlers: cloned}
}

func (h *multiHandler) WithGroup(name string) slog.Handler {
	cloned := make([]slog.Handler, 0, len(h.handlers))
	for _, handler := range h.handlers {
		cloned = append(cloned, handler.WithGroup(name))
	}
	return &multiHandler{handlers: cloned}
}
