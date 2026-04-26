package logger

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"sync"
	"time"
)

const (
	colorReset  = "\033[0m"
	colorGreen  = "\033[38;2;13;188;121m"
	colorYellow = "\033[38;2;229;229;16m"
	colorRed    = "\033[38;2;215;89;81m"
	colorBlue   = "\033[38;2;41;184;219m"
	colorPurple = "\033[38;2;214;112;208m"
)

const maxLevelWidth = len("ERROR")

type boundAttr struct {
	prefix string
	attr   slog.Attr
}

type flatAttr struct {
	key   string
	value string
}

type prettyHandler struct {
	w           io.Writer
	mu          *sync.Mutex
	minLevel    slog.Level
	enableColor bool
	attrs       []boundAttr
	groups      []string
}

func newPrettyHandler(w io.Writer, minLevel slog.Level, enableColor bool) slog.Handler {
	return &prettyHandler{
		w:           w,
		mu:          &sync.Mutex{},
		minLevel:    minLevel,
		enableColor: enableColor,
	}
}

func (h *prettyHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.minLevel
}

func (h *prettyHandler) Handle(_ context.Context, record slog.Record) error {
	attrs := make([]flatAttr, 0, record.NumAttrs()+len(h.attrs))

	for _, item := range h.attrs {
		flattenAttr(item.prefix, item.attr, &attrs)
	}

	prefix := strings.Join(h.groups, ".")
	record.Attrs(func(attr slog.Attr) bool {
		flattenAttr(prefix, attr, &attrs)
		return true
	})

	var component string
	var rest []string

	for _, item := range attrs {
		switch item.key {
		case FieldComponent:
			component = item.value
		case FieldService:
			if component == "" {
				component = item.value
			}
		default:
			if item.value != "" {
				rest = append(rest, fmt.Sprintf("%s=%s", item.key, item.value))
			}
		}
	}

	levelText := padRight(LevelString(record.Level), maxLevelWidth)
	timeText := record.Time.Format("15:04:05 02/01/2006")
	levelColor := h.colorForLevel(record.Level)

	var b strings.Builder

	// [Go] time LEVEL
	b.WriteString(h.paint("[Go]", levelColor))
	b.WriteString(" ")
	b.WriteString(h.paint(timeText, levelColor))
	b.WriteString(" ")
	b.WriteString(h.paint(levelText, levelColor))

	// [Component]
	if component != "" {
		b.WriteString(" ")
		b.WriteString(h.paint("["+component+"]", colorYellow))
	}

	// msg
	if record.Message != "" {
		b.WriteString(" ")
		b.WriteString(h.paint(record.Message, levelColor))
	}

	// attrs
	if len(rest) > 0 {
		b.WriteString(" ")
		b.WriteString(h.paint(strings.Join(rest, " "), levelColor))
	}

	line := b.String()

	h.mu.Lock()
	defer h.mu.Unlock()

	_, err := fmt.Fprintln(h.w, line)
	return err
}

func (h *prettyHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	cloned := *h
	cloned.attrs = append([]boundAttr{}, h.attrs...)

	prefix := strings.Join(h.groups, ".")
	for _, attr := range attrs {
		cloned.attrs = append(cloned.attrs, boundAttr{
			prefix: prefix,
			attr:   attr,
		})
	}

	return &cloned
}

func (h *prettyHandler) WithGroup(name string) slog.Handler {
	cloned := *h
	cloned.groups = append([]string{}, h.groups...)
	cloned.groups = append(cloned.groups, name)
	return &cloned
}

func (h *prettyHandler) colorForLevel(level slog.Level) string {
	switch {
	case level == LevelFatal:
		return colorRed
	case level >= slog.LevelError:
		return colorRed
	case level >= slog.LevelWarn:
		return colorYellow
	case level == slog.LevelInfo:
		return colorGreen
	case level <= slog.LevelDebug:
		return colorPurple
	default:
		return colorBlue
	}
}

func (h *prettyHandler) paint(s, color string) string {
	if !h.enableColor || color == "" {
		return s
	}
	return color + s + colorReset
}

func flattenAttr(prefix string, attr slog.Attr, out *[]flatAttr) {
	attr.Value = attr.Value.Resolve()

	if attr.Key == "" {
		return
	}

	key := attr.Key
	if prefix != "" {
		key = prefix + "." + key
	}

	if attr.Value.Kind() == slog.KindGroup {
		for _, nested := range attr.Value.Group() {
			flattenAttr(key, nested, out)
		}
		return
	}

	*out = append(*out, flatAttr{
		key:   key,
		value: valueToString(attr.Value),
	})
}

func valueToString(v slog.Value) string {
	switch v.Kind() {
	case slog.KindString:
		return v.String()
	case slog.KindInt64:
		return fmt.Sprintf("%d", v.Int64())
	case slog.KindUint64:
		return fmt.Sprintf("%d", v.Uint64())
	case slog.KindFloat64:
		return fmt.Sprintf("%f", v.Float64())
	case slog.KindBool:
		return fmt.Sprintf("%t", v.Bool())
	case slog.KindDuration:
		return v.Duration().String()
	case slog.KindTime:
		return v.Time().Format(time.RFC3339)
	default:
		return fmt.Sprintf("%v", v.Any())
	}
}

func padRight(s string, n int) string {
	if len(s) >= n {
		return s
	}
	return s + strings.Repeat(" ", n-len(s))
}
