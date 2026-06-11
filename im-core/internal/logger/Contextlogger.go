package logger

import (
	"context"
	"log/slog"
	"os"
	"sync"
	"time"

	"gorm.io/gorm/logger"
)

var (
	defaultLogger *slog.Logger
	loggerOnce    sync.Once
	logLevel      slog.Level
	logFormat     string
	sqlLogLevel   logger.LogLevel
)

func init() {
	logLevel = parseLogLevel(os.Getenv("LOG_LEVEL"))
	logFormat = os.Getenv("LOG_FORMAT")
	if logFormat == "" {
		logFormat = "json"
	}
	sqlLogLevel = parseSQLLogLevel(os.Getenv("SQL_LOG_LEVEL"))
}

func parseLogLevel(level string) slog.Level {
	switch level {
	case "debug", "DEBUG":
		return slog.LevelDebug
	case "warn", "WARN":
		return slog.LevelWarn
	case "error", "ERROR":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func parseSQLLogLevel(level string) logger.LogLevel {
	switch level {
	case "silent", "SILENT", "off", "OFF":
		return logger.Silent
	case "error", "ERROR":
		return logger.Error
	case "warn", "WARN":
		return logger.Warn
	case "info", "INFO", "all", "ALL":
		return logger.Info
	default:
		return logger.Warn
	}
}

func buildHandler() slog.Handler {
	opts := &slog.HandlerOptions{
		Level:     logLevel,
		AddSource: true,
	}

	var base slog.Handler
	if logFormat == "text" {
		base = slog.NewTextHandler(os.Stdout, opts)
	} else {
		base = slog.NewJSONHandler(os.Stdout, opts)
	}
	return &RequestIDHandler{Handler: base}
}

func DefaultLogger() *slog.Logger {
	loggerOnce.Do(func() {
		defaultLogger = slog.New(buildHandler())
	})
	return defaultLogger
}

func GetSLogger() *slog.Logger {
	return DefaultLogger()
}

func SetDefaultLogger() {
	slog.SetDefault(DefaultLogger())
}

func GORMLogger() logger.Interface {
	return logger.New(
		slog.NewLogLogger(DefaultLogger().Handler(), slog.LevelInfo),
		logger.Config{
			SlowThreshold:             500 * time.Millisecond,
			LogLevel:                  sqlLogLevel,
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	)
}

type contextKey string

const requestIDKey contextKey = "request_id"

func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey, requestID)
}

func RequestIDFromContext(ctx context.Context) string {
	if v := ctx.Value(requestIDKey); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

type RequestIDHandler struct {
	slog.Handler
}

func (h *RequestIDHandler) Handle(ctx context.Context, r slog.Record) error {
	if rid := RequestIDFromContext(ctx); rid != "" {
		r.AddAttrs(slog.String("request_id", rid))
	}
	return h.Handler.Handle(ctx, r)
}
