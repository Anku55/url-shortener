package logger

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"testing"
)

func TestLoggerDebugLevel(t *testing.T) {
	var buffer bytes.Buffer

	logger := NewWithWriter(slog.LevelDebug, &buffer)

	logger.Debug("debug message")

	output := buffer.String()

	if output == "" {
		t.Fatal("expected debug log, got empty output")
	}

	var record map[string]any

	if err := json.Unmarshal([]byte(output), &record); err != nil {
		t.Fatalf("expected valid JSON, got error: %v", err)
	}

	if record["msg"] != "debug message" {
		t.Errorf("expected message %q, got %v", "debug message", record["msg"])
	}

	if record["level"] != "DEBUG" {
		t.Errorf("expected level DEBUG, got %v", record["level"])
	}
}

func TestLoggerInfoLevel(t *testing.T) {
	var buffer bytes.Buffer

	logger := NewWithWriter(slog.LevelInfo, &buffer)

	logger.Info("info message")

	output := buffer.String()

	if output == "" {
		t.Fatal("expected info log, got empty output")
	}

	var record map[string]any

	if err := json.Unmarshal([]byte(output), &record); err != nil {
		t.Fatalf("expected valid JSON, got error: %v", err)
	}

	if record["msg"] != "info message" {
		t.Errorf("expected message %q, got %v", "info message", record["msg"])
	}

	if record["level"] != "INFO" {
		t.Errorf("expected level INFO, got %v", record["level"])
	}
}

func TestLoggerWarnLevel(t *testing.T) {
	var buffer bytes.Buffer

	logger := NewWithWriter(slog.LevelWarn, &buffer)

	logger.Warn("warn message")

	output := buffer.String()

	if output == "" {
		t.Fatal("expected warn log, got empty output")
	}

	var record map[string]any

	if err := json.Unmarshal([]byte(output), &record); err != nil {
		t.Fatalf("expected valid JSON, got error: %v", err)
	}

	if record["msg"] != "warn message" {
		t.Errorf("expected message %q, got %v", "warn message", record["msg"])
	}

	if record["level"] != "WARN" {
		t.Errorf("expected level WARN, got %v", record["level"])
	}
}

func TestLoggerErrorLevel(t *testing.T) {
	var buffer bytes.Buffer

	logger := NewWithWriter(slog.LevelError, &buffer)

	logger.Error("error message")

	output := buffer.String()

	if output == "" {
		t.Fatal("expected error log, got empty output")
	}

	var record map[string]any

	if err := json.Unmarshal([]byte(output), &record); err != nil {
		t.Fatalf("expected valid JSON, got error: %v", err)
	}

	if record["msg"] != "error message" {
		t.Errorf("expected message %q, got %v", "error message", record["msg"])
	}

	if record["level"] != "ERROR" {
		t.Errorf("expected level ERROR, got %v", record["level"])
	}
}

func TestLoggerFiltersBelowConfiguredLevel(t *testing.T) {
	tests := []struct {
		name  string
		level slog.Level
		log   func(*slog.Logger)
	}{
		{
			name:  "INFO filters DEBUG",
			level: slog.LevelInfo,
			log: func(logger *slog.Logger) {
				logger.Debug("debug message")
			},
		},
		{
			name:  "WARN filters INFO",
			level: slog.LevelWarn,
			log: func(logger *slog.Logger) {
				logger.Info("info message")
			},
		},
		{
			name:  "ERROR filters WARN",
			level: slog.LevelError,
			log: func(logger *slog.Logger) {
				logger.Warn("warn message")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buffer bytes.Buffer

			logger := NewWithWriter(tt.level, &buffer)

			tt.log(logger)

			if buffer.Len() != 0 {
				t.Errorf("expected message to be filtered, got: %s", buffer.String())
			}
		})
	}
}
