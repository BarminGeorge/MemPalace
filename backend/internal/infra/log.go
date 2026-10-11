package infra

import (
	"io"
	"log/slog"
	"strings"
	"time"
)

// ServiceName tags every log line so backends filter a single service.
const ServiceName = "mempalace"

// JSONHandler returns a slog handler emitting timestamp, lowercase level
// and message keys instead of the slog defaults time/level/msg.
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
