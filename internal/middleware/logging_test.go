package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestLogger(buffer *bytes.Buffer) *slog.Logger {
	handler := slog.NewJSONHandler(buffer, nil)
	return slog.New(handler)
}

func decodeLogRecord(t *testing.T, output string) map[string]any {
	t.Helper()

	var record map[string]any

	if err := json.Unmarshal([]byte(output), &record); err != nil {
		t.Fatalf("failed to decode JSON log: %v", err)
	}

	return record
}

func TestLoggingMiddleware(t *testing.T) {
	var buffer bytes.Buffer
	logger := newTestLogger(&buffer)

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	handler := LoggingMiddleware(logger)(nextHandler)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	record := decodeLogRecord(t, buffer.String())

	if record["msg"] != "HTTP request completed" {
		t.Errorf("unexpected log message: %v", record["msg"])
	}

	if record["method"] != http.MethodGet {
		t.Errorf("expected method GET, got %v", record["method"])
	}

	if record["path"] != "/health" {
		t.Errorf("expected path /health, got %v", record["path"])
	}

	if record["status"] != float64(http.StatusOK) {
		t.Errorf("expected status 200, got %v", record["status"])
	}

	if record["duration"] == nil {
		t.Error("expected duration attribute in log")
	}
}

func TestLoggingMiddlewareStatusCode(t *testing.T) {
	var buffer bytes.Buffer
	logger := newTestLogger(&buffer)

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	})

	handler := LoggingMiddleware(logger)(nextHandler)

	req := httptest.NewRequest(http.MethodPost, "/shorten", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	record := decodeLogRecord(t, buffer.String())

	if record["status"] != float64(http.StatusCreated) {
		t.Errorf("expected status 201, got %v", record["status"])
	}

	if rec.Code != http.StatusCreated {
		t.Errorf("expected HTTP response 201, got %d", rec.Code)
	}
}

func TestLoggingMiddlewareRequestID(t *testing.T) {
	var buffer bytes.Buffer
	logger := newTestLogger(&buffer)

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	loggingHandler := LoggingMiddleware(logger)(nextHandler)

	handler := RequestIDMiddleware(loggingHandler)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	record := decodeLogRecord(t, buffer.String())

	logRequestID, ok := record["request_id"].(string)
	if !ok || logRequestID == "" {
		t.Fatal("expected non-empty request_id in structured log")
	}

	headerRequestID := rec.Header().Get(RequestIDHeader)

	if logRequestID != headerRequestID {
		t.Errorf(
			"expected logged request ID %q to match response header %q",
			logRequestID,
			headerRequestID,
		)
	}
}

func TestLoggingMiddlewareLogLevels(t *testing.T) {
	tests := []struct {
		name          string
		statusCode    int
		expectedLevel string
	}{
		{
			name:          "Successful request",
			statusCode:    http.StatusOK,
			expectedLevel: "INFO",
		},
		{
			name:          "Client error",
			statusCode:    http.StatusBadRequest,
			expectedLevel: "WARN",
		},
		{
			name:          "Server error",
			statusCode:    http.StatusInternalServerError,
			expectedLevel: "ERROR",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buffer bytes.Buffer
			logger := newTestLogger(&buffer)

			nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.statusCode)
			})

			handler := LoggingMiddleware(logger)(nextHandler)

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			record := decodeLogRecord(t, buffer.String())

			if record["level"] != tt.expectedLevel {
				t.Errorf(
					"expected level %s, got %v",
					tt.expectedLevel,
					record["level"],
				)
			}
		})
	}
}

func TestLoggingMiddlewareNilLogger(t *testing.T) {
	var buffer bytes.Buffer

	previousLogger := slog.Default()
	testLogger := newTestLogger(&buffer)

	slog.SetDefault(testLogger)
	t.Cleanup(func() {
		slog.SetDefault(previousLogger)
	})

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	handler := LoggingMiddleware(nil)(nextHandler)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if buffer.Len() == 0 {
		t.Fatal("expected default logger to produce a log")
	}

	record := decodeLogRecord(t, buffer.String())

	if record["msg"] != "HTTP request completed" {
		t.Errorf("unexpected log message: %v", record["msg"])
	}
}
