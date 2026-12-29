package logger

import (
	"io"
	"log/slog"
	"os"
)

func New(level slog.Level) *slog.Logger {
	return NewWithWriter(level, os.Stdout)
}

func NewWithWriter(level slog.Level, output io.Writer) *slog.Logger {
	handler := slog.NewJSONHandler(output, &slog.HandlerOptions{
		Level: level,
	})

	return slog.New(handler)
}
