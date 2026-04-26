package logger

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"time"
)

var defaultLogger atomic.Pointer[Logger]

type Logger struct {
	base    *slog.Logger
	cfg     Config
	closers []io.Closer
}

func New(cfg Config) (*Logger, error) {
	cfg, minLevel, err := cfg.Normalize()
	if err != nil {
		return nil, err
	}

	handlers := make([]slog.Handler, 0, 2)
	closers := make([]io.Closer, 0, 5)

	if cfg.Console.Enabled {
		consoleHandler := buildConsoleHandler(cfg, minLevel)
		handlers = append(handlers, consoleHandler)
	}

	if cfg.File.Enabled {
		fileHandlers, fileClosers, err := buildFileHandlers(cfg, minLevel)
		if err != nil {
			return nil, err
		}
		handlers = append(handlers, fileHandlers...)
		closers = append(closers, fileClosers...)
	}

	if len(handlers) == 0 {
		handlers = append(handlers, slog.NewJSONHandler(io.Discard, nil))
	}

	root := slog.New(newMultiHandler(handlers...)).With(
		slog.String(FieldService, cfg.ServiceName),
		slog.String(FieldEnv, string(cfg.Env)),
	)

	l := &Logger{
		base:    root,
		cfg:     cfg,
		closers: closers,
	}

	SetDefault(l)
	return l, nil
}

func buildConsoleHandler(cfg Config, minLevel slog.Level) slog.Handler {
	var h slog.Handler

	if cfg.Console.Pretty {
		h = newPrettyHandler(os.Stdout, minLevel, cfg.Console.EnableColor)
	} else {
		h = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level:       minLevel,
			ReplaceAttr: replaceAttr,
		})
	}

	return newCallerHandler(cfg.Env, h)
}

func buildFileHandlers(cfg Config, minLevel slog.Level) ([]slog.Handler, []io.Closer, error) {
	baseDir := filepath.Join(cfg.File.Dir, cfg.ServiceName, string(cfg.Env))

	if !cfg.File.SplitByLevel {
		w := newRotatingFileWriter(baseDir, cfg.File.MaxSizeMB, cfg.File.MaxAgeDays, cfg.File.CompressOldFiles)

		var h slog.Handler
		h = slog.NewJSONHandler(w, &slog.HandlerOptions{
			Level:       minLevel,
			ReplaceAttr: replaceAttr,
		})
		h = newCallerHandler(cfg.Env, h)

		return []slog.Handler{h}, []io.Closer{w}, nil
	}

	type levelTarget struct {
		name  string
		level slog.Level
	}

	targets := []levelTarget{
		{name: "debug", level: slog.LevelDebug},
		{name: "info", level: slog.LevelInfo},
		{name: "warn", level: slog.LevelWarn},
		{name: "error", level: slog.LevelError},
		{name: "fatal", level: LevelFatal},
	}

	handlers := make([]slog.Handler, 0, len(targets))
	closers := make([]io.Closer, 0, len(targets))

	for _, target := range targets {
		levelDir := filepath.Join(baseDir, target.name)
		w := newRotatingFileWriter(levelDir, cfg.File.MaxSizeMB, cfg.File.MaxAgeDays, cfg.File.CompressOldFiles)

		base := slog.NewJSONHandler(w, &slog.HandlerOptions{
			Level:       target.level,
			ReplaceAttr: replaceAttr,
		})

		h := newExactLevelHandler(minLevel, target.level, base)
		h = newCallerHandler(cfg.Env, h)

		handlers = append(handlers, h)
		closers = append(closers, w)
	}

	return handlers, closers, nil
}

func replaceAttr(groups []string, attr slog.Attr) slog.Attr {
	if len(groups) > 0 {
		return attr
	}

	if attr.Key == slog.LevelKey {
		if level, ok := attr.Value.Any().(slog.Level); ok {
			attr.Value = slog.StringValue(LevelString(level))
		}
	}

	return attr
}

func SetDefault(l *Logger) {
	if l != nil {
		defaultLogger.Store(l)
	}
}

func Default() *Logger {
	if l := defaultLogger.Load(); l != nil {
		return l
	}
	return &Logger{
		base: slog.New(slog.NewJSONHandler(io.Discard, nil)),
	}
}

func (l *Logger) With(attrs ...slog.Attr) *Logger {
	if l == nil {
		return Default().With(attrs...)
	}
	if len(attrs) == 0 {
		return l
	}
	return &Logger{
		base: slog.New(l.base.Handler().WithAttrs(attrs)),
		cfg:  l.cfg,
	}
}

func (l *Logger) WithComponent(component string) *Logger {
	if component == "" {
		return l
	}
	return l.With(slog.String(FieldComponent, component))
}

func (l *Logger) WithMetadata(p AttrProvider) *Logger {
	if l == nil {
		return Default().WithMetadata(p)
	}
	if p == nil {
		return l
	}
	return l.With(p.LogAttrs()...)
}

func (l *Logger) WithGRPCMethod(method string) *Logger {
	if method == "" {
		return l
	}
	return l.With(slog.String(FieldGRPCMethod, method))
}

func (l *Logger) logAttrs(ctx context.Context, level slog.Level, msg string, attrs ...slog.Attr) {
	if l == nil {
		Default().logAttrs(ctx, level, msg, attrs...)
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if !l.base.Enabled(ctx, level) {
		return
	}

	var pcs [1]uintptr
	runtime.Callers(4, pcs[:])

	r := slog.NewRecord(time.Now(), level, msg, pcs[0])
	r.AddAttrs(attrs...)

	_ = l.base.Handler().Handle(ctx, r)
}

func (l *Logger) logAttrsNoCtx(level slog.Level, msg string, attrs ...slog.Attr) {
	l.logAttrs(context.Background(), level, msg, attrs...)
}

func (l *Logger) Close() error {
	if l == nil {
		return nil
	}

	var errs []error
	for _, closer := range l.closers {
		if err := closer.Close(); err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) == 0 {
		return nil
	}
	return fmt.Errorf("close logger: %v", errs)
}

func (l *Logger) LogContext(ctx context.Context, level slog.Level, msg string, attrs ...slog.Attr) {
	if l == nil {
		Default().LogContext(ctx, level, msg, attrs...)
		return
	}
	l.base.LogAttrs(ctx, level, msg, attrs...)
}

func (l *Logger) Debug(msg string, attrs ...slog.Attr) {
	l.logAttrsNoCtx(slog.LevelDebug, msg, attrs...)
}

func (l *Logger) Info(msg string, attrs ...slog.Attr) {
	l.logAttrsNoCtx(slog.LevelInfo, msg, attrs...)
}

func (l *Logger) Warn(msg string, attrs ...slog.Attr) {
	l.logAttrsNoCtx(slog.LevelWarn, msg, attrs...)
}

func (l *Logger) Error(msg string, attrs ...slog.Attr) {
	l.logAttrsNoCtx(slog.LevelError, msg, attrs...)
}

func (l *Logger) Fatal(msg string, attrs ...slog.Attr) {
	l.logAttrsNoCtx(LevelFatal, msg, attrs...)
}

func (l *Logger) DebugContext(ctx context.Context, msg string, attrs ...slog.Attr) {
	l.logAttrs(ctx, slog.LevelDebug, msg, attrs...)
}

func (l *Logger) InfoContext(ctx context.Context, msg string, attrs ...slog.Attr) {
	l.logAttrs(ctx, slog.LevelInfo, msg, attrs...)
}

func (l *Logger) WarnContext(ctx context.Context, msg string, attrs ...slog.Attr) {
	l.logAttrs(ctx, slog.LevelWarn, msg, attrs...)
}

func (l *Logger) ErrorContext(ctx context.Context, msg string, attrs ...slog.Attr) {
	l.logAttrs(ctx, slog.LevelError, msg, attrs...)
}

func (l *Logger) FatalContext(ctx context.Context, msg string, attrs ...slog.Attr) {
	l.logAttrs(ctx, LevelFatal, msg, attrs...)
}

// import (
// 	"fmt"
// 	"os"
// 	"path/filepath"
// 	"runtime"
// 	"strings"
// 	"sync"
// 	"time"

// 	"github.com/rs/zerolog"
// )

// // Color codes for NestJS-style console output.
// const (
// 	colorReset  = "\033[0m"
// 	colorGreen  = "\033[38;2;13;188;121m"
// 	colorYellow = "\033[38;2;229;229;16m"
// 	colorRed    = "\033[38;2;215;89;81m"
// 	colorBlue   = "\033[38;2;41;184;219m"
// 	colorPurple = "\033[38;2;214;112;208m"
// )

// // Logger provides NestJS-style colored console output and structured JSON file logging.
// type Logger struct {
// 	appName          string
// 	showDurationDiff bool
// 	lastLogTime      time.Time
// 	isFirstLog       bool
// }

// // ---- File logging (structured JSON via zerolog) ----

// var (
// 	logDir      string
// 	logMu       sync.Mutex
// 	currentDate string
// 	logFile     *os.File
// 	fileLogger  = zerolog.Nop()
// )

// // dailyFileWriter is an io.Writer that rotates log files daily.
// type dailyFileWriter struct{}

// func (w *dailyFileWriter) Write(p []byte) (n int, err error) {
// 	logMu.Lock()
// 	defer logMu.Unlock()
// 	if err := rotateLogFile(); err != nil {
// 		return 0, err
// 	}
// 	if logFile == nil {
// 		return len(p), nil
// 	}
// 	return logFile.Write(p)
// }

// // InitFileLogger initializes file logging to the given directory.
// // Log files are created per day, e.g., 2026-03-09.log (JSON format).
// func InitFileLogger(logDirectory string) error {
// 	logDir = logDirectory
// 	if err := os.MkdirAll(logDir, 0755); err != nil {
// 		return fmt.Errorf("failed to create log directory: %w", err)
// 	}
// 	if err := rotateLogFile(); err != nil {
// 		return err
// 	}
// 	fileLogger = zerolog.New(&dailyFileWriter{}).With().Timestamp().Logger()
// 	return nil
// }

// func rotateLogFile() error {
// 	today := time.Now().Format("2006-01-02")
// 	if today == currentDate && logFile != nil {
// 		return nil
// 	}
// 	if logFile != nil {
// 		logFile.Close()
// 	}
// 	fp := filepath.Join(logDir, today+".log")
// 	f, err := os.OpenFile(fp, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
// 	if err != nil {
// 		return fmt.Errorf("failed to open log file %s: %w", fp, err)
// 	}
// 	logFile = f
// 	currentDate = today
// 	return nil
// }

// // ---- Helpers ----

// func colorForLevel(level string) string {
// 	switch level {
// 	case "LOG":
// 		return colorGreen
// 	case "ERROR", "FATAL":
// 		return colorRed
// 	case "WARN":
// 		return colorYellow
// 	case "DEBUG":
// 		return colorPurple
// 	case "VERBOSE":
// 		return colorBlue
// 	default:
// 		return colorReset
// 	}
// }

// func zerologLevel(level string) zerolog.Level {
// 	switch level {
// 	case "LOG":
// 		return zerolog.InfoLevel
// 	case "ERROR":
// 		return zerolog.ErrorLevel
// 	case "WARN":
// 		return zerolog.WarnLevel
// 	case "DEBUG":
// 		return zerolog.DebugLevel
// 	case "VERBOSE":
// 		return zerolog.TraceLevel
// 	case "FATAL":
// 		return zerolog.FatalLevel
// 	default:
// 		return zerolog.InfoLevel
// 	}
// }

// func callerName(skip int) string {
// 	_, file, line, ok := runtime.Caller(skip)
// 	if !ok {
// 		return "unknown"
// 	}
// 	parts := strings.Split(filepath.ToSlash(file), "/")
// 	if len(parts) > 2 {
// 		file = strings.Join(parts[len(parts)-2:], "/")
// 	}
// 	return fmt.Sprintf("%s:%d", file, line)
// }

// // ---- Global convenience function ----

// // Errf logs a formatted error message with caller info.
// func Errf(format string, args ...any) {
// 	caller := callerName(2)
// 	l := NewLogger(caller)
// 	l.logf("ERROR", format, args...)
// }

// // ---- Constructors ----

// // NewLogger creates a Logger without duration tracking.
// func NewLogger(appName string) *Logger {
// 	return &Logger{
// 		appName:          appName,
// 		showDurationDiff: false,
// 		lastLogTime:      time.Now(),
// 		isFirstLog:       true,
// 	}
// }

// // NewLoggerWithDurationDiff creates a Logger that shows elapsed time between log calls.
// func NewLoggerWithDurationDiff(appName string) *Logger {
// 	return &Logger{
// 		appName:          appName,
// 		showDurationDiff: true,
// 		lastLogTime:      time.Now(),
// 		isFirstLog:       true,
// 	}
// }

// // ---- Internal logging ----

// func (l *Logger) calculateDuration() string {
// 	if !l.showDurationDiff {
// 		return ""
// 	}
// 	if l.isFirstLog {
// 		l.isFirstLog = false
// 		l.lastLogTime = time.Now()
// 	}
// 	ms := time.Since(l.lastLogTime).Milliseconds()
// 	l.lastLogTime = time.Now()
// 	return fmt.Sprintf("+%d ms", ms)
// }

// func (l *Logger) log(level, message string) {
// 	pid := os.Getpid()
// 	formattedTime := time.Now().Format("02/01/2006, 15:04:05")
// 	duration := l.calculateDuration()
// 	color := colorForLevel(level)

// 	// NestJS-style colored console output
// 	fmt.Fprintf(os.Stdout,
// 		"%s[Go] %-5d —%s %s%s %-7s %s[%s]%s %s %s%s%s\n",
// 		color, pid, colorReset,
// 		formattedTime, color, level,
// 		colorYellow, l.appName, color,
// 		message,
// 		colorYellow, duration, colorReset,
// 	)

// 	// Structured JSON file output via zerolog
// 	if logDir != "" {
// 		fileLogger.WithLevel(zerologLevel(level)).
// 			Str("app", l.appName).
// 			Msg(message)
// 	}
// }

// func (l *Logger) logf(level, format string, args ...any) {
// 	l.log(level, fmt.Sprintf(format, args...))
// }

// // ---- Public methods ----

// func (l *Logger) Log(message string)                  { l.log("LOG", message) }
// func (l *Logger) Logf(format string, args ...any)     { l.logf("LOG", format, args...) }
// func (l *Logger) Error(message string)                { l.log("ERROR", message) }
// func (l *Logger) Errorf(format string, args ...any)   { l.logf("ERROR", format, args...) }
// func (l *Logger) Warn(message string)                 { l.log("WARN", message) }
// func (l *Logger) Warnf(format string, args ...any)    { l.logf("WARN", format, args...) }
// func (l *Logger) Debug(message string)                { l.log("DEBUG", message) }
// func (l *Logger) Debugf(format string, args ...any)   { l.logf("DEBUG", format, args...) }
// func (l *Logger) Verbose(message string)              { l.log("VERBOSE", message) }
// func (l *Logger) Verbosef(format string, args ...any) { l.logf("VERBOSE", format, args...) }

// func (l *Logger) Fatal(message string) {
// 	l.log("FATAL", message)
// 	os.Exit(1)
// }

// func (l *Logger) Fatalf(format string, args ...any) {
// 	l.logf("FATAL", format, args...)
// 	os.Exit(1)
// }

// func (l *Logger) SetShowDurationDiff(show bool) { l.showDurationDiff = show }
// func (l *Logger) SetAppName(appName string)     { l.appName = appName }
// func (l *Logger) ResetTimer()                   { l.lastLogTime = time.Now() }
