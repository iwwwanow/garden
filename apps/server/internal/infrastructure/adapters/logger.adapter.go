package adapters

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/iwwwanow/garden/apps/server/internal/application/ports"
	"github.com/iwwwanow/garden/apps/server/internal/infrastructure/shared"
)

// SlogLogger is a structured JSON logger with redaction on write.
type SlogLogger struct {
	info      *slog.Logger
	appLogger *slog.Logger
}

var _ ports.Logger = (*SlogLogger)(nil)

func NewSlogLogger(redactor *shared.Redactor) *SlogLogger {
	replace := func(_ []string, a slog.Attr) slog.Attr {
		switch a.Value.Kind() {
		case slog.KindString:
			return slog.String(a.Key, redactor.Redact(a.Value.String()))
		case slog.KindAny:
			anyVal := a.Value.Any()
			if err, ok := anyVal.(error); ok {
				return slog.String(a.Key, redactor.Redact(err.Error()))
			}
			return slog.String(a.Key, redactor.Redact(fmt.Sprint(anyVal)))
		default:
			return a
		}
	}
	infoHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{ReplaceAttr: replace})
	errorHandler := slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{ReplaceAttr: replace})
	return &SlogLogger{
		info:      slog.New(infoHandler),
		appLogger: slog.New(errorHandler),
	}
}

func (l *SlogLogger) Info(msg string, args ...any) {
	l.info.Log(context.Background(), slog.LevelInfo, msg, normalizeArgs(args)...)
}

func (l *SlogLogger) Error(msg string, args ...any) {
	l.appLogger.Log(context.Background(), slog.LevelError, msg, normalizeArgs(args)...)
}

func normalizeArgs(args []any) []any {
	if len(args)%2 == 0 {
		return args
	}
	out := make([]any, 0, len(args)+1)
	out = append(out, args...)
	return append(out, "!BADKEY")
}
