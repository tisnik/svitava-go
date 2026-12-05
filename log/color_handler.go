package log

import (
	"context"
	"fmt"
	"log/slog"
	"os"
)

type ColorHandler struct {
	minLevel slog.Level
}

func New(minLevel slog.Level) *ColorHandler {
	return &ColorHandler{minLevel: minLevel}
}

func (h *ColorHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.minLevel
}

func (h *ColorHandler) Handle(_ context.Context, r slog.Record) error {
	color := "\033[0m"
	switch {
	case r.Level >= slog.LevelError:
		color = "\033[31m" // red
	case r.Level >= slog.LevelWarn:
		color = "\033[33m" // yellow
	case r.Level <= slog.LevelDebug:
		color = "\033[90m" // gray
	case r.Level >= slog.LevelInfo:
		color = "\033[32m" // green
	}

	_, err := fmt.Fprintf(os.Stderr, "%s%s\t%s\033[0m\n",
		color, r.Level, r.Message)
	return err
}

func (h *ColorHandler) WithAttrs([]slog.Attr) slog.Handler { return h }
func (h *ColorHandler) WithGroup(string) slog.Handler      { return h }
