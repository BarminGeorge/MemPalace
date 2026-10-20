package logging

import (
	"io"
	"log/slog"
	"strings"
	"time"
)

const ServiceName = "mempalace"

func JSONHandler(w io.Writer) slog.Handler {
	return slog.NewJSONHandler(w, &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			switch a.Key {
			case slog.TimeKey:
				if t, ok := a.Value.Any().(time.Time); ok {
					return slog.String("timestamp", t.UTC().Format(time.RFC3339Nano))
				}
				return slog.String("timestamp", a.Value.String())
			case slog.LevelKey:
				if s, ok := a.Value.Any().(string); ok {
					return slog.String("level", strings.ToLower(s))
				}
				return slog.String("level", strings.ToLower(a.Value.String()))
			case slog.MessageKey:
				a.Key = "message"
			}
			return a
		},
	})
}
