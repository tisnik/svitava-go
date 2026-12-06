package log

import (
	"context"
	"fmt"
	"log/slog"
	"os"
)

const timeFormat = "2006-01-02 15:04:05"

type ColorHandler struct {
	minLevel slog.Level
}

func init() {
	slog.SetDefault(slog.New(New(slog.LevelDebug)))
}

func New(minLevel slog.Level) *ColorHandler {
	return &ColorHandler{minLevel: minLevel}
}

func (h *ColorHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.minLevel
}

func (h *ColorHandler) Handle(_ context.Context, r slog.Record) error {
	color := reset
	switch {
	case r.Level >= slog.LevelError:
		color = red
	case r.Level >= slog.LevelWarn:
		color = yellow
	case r.Level <= slog.LevelDebug:
		color = gray
	case r.Level >= slog.LevelInfo:
		color = green
	}

	_, err := fmt.Fprintf(os.Stderr, "%s  %s%s\t%s",
		r.Time.Format(timeFormat), color, r.Level, r.Message)

	r.Attrs(func(a slog.Attr) bool {
		a.Value = a.Value.Resolve()
		fmt.Fprintf(os.Stderr, " %s%s=%s%v", cyan, a.Key, magenta, a.Value)
		return true
	})
	fmt.Fprintln(os.Stderr, reset)
	return err
}

func (h *ColorHandler) WithAttrs([]slog.Attr) slog.Handler {
	return h
}

func (h *ColorHandler) WithGroup(string) slog.Handler {
	return h
}
