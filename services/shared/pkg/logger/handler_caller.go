package logger

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"runtime"
	"strings"
)

type callerHandler struct {
	env      Env
	delegate slog.Handler
}

func newCallerHandler(env Env, delegate slog.Handler) slog.Handler {
	return &callerHandler{
		env:      env,
		delegate: delegate,
	}
}

func (h *callerHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.delegate.Enabled(ctx, level)
}

func (h *callerHandler) Handle(ctx context.Context, record slog.Record) error {
	if shouldAddCaller(h.env, record.Level) && record.PC != 0 {
		frames := runtime.CallersFrames([]uintptr{record.PC})
		frame, _ := frames.Next()
		record.AddAttrs(slog.String(FieldCaller, shortCaller(frame.File, frame.Line)))
	}
	return h.delegate.Handle(ctx, record)
}

func (h *callerHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &callerHandler{
		env:      h.env,
		delegate: h.delegate.WithAttrs(attrs),
	}
}

func (h *callerHandler) WithGroup(name string) slog.Handler {
	return &callerHandler{
		env:      h.env,
		delegate: h.delegate.WithGroup(name),
	}
}

func shouldAddCaller(env Env, level slog.Level) bool {
	if IsProduction(env) {
		return level >= slog.LevelError
	}
	return true
}

func shortCaller(file string, line int) string {
	if file == "" {
		return "unknown"
	}
	file = filepath.ToSlash(file)
	parts := strings.Split(file, "/")
	if len(parts) > 2 {
		file = strings.Join(parts[len(parts)-2:], "/")
	}
	return fmt.Sprintf("%s:%d", file, line)
}
