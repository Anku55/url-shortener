package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Anku55/url-shortener/internal/middleware"
	requestid "github.com/Anku55/url-shortener/internal/requestid"
	"github.com/Anku55/url-shortener/internal/service"
	"github.com/Anku55/url-shortener/internal/storage"
)

func newTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestRedirect(t *testing.T) {
	store := storage.NewMemoryStorage()
	urlService := service.NewURLService(store, service.GenerateShortCode)
	urlHandler := NewURLHandler(urlService, newTestLogger())

	shortCode := "abc123"
	originalURL := "https://github.com"

	if err := store.Set(context.Background(), shortCode, originalURL); err != nil {
		t.Fatalf("failed to seed storage: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/abc123", nil)
	recorder := httptest.NewRecorder()

	urlHandler.Redirect(recorder, req)

	if recorder.Code != http.StatusFound {
		t.Fatalf("expected status %d, got %d",
			http.StatusFound, recorder.Code)
	}

	location := recorder.Header().Get("Location")

	if location != originalURL {
		t.Fatalf("expected location %s, got %s",
			originalURL, location)
	}
}

func TestRedirectNotFound(t *testing.T) {
	store := storage.NewMemoryStorage()
	urlService := service.NewURLService(
		store,
		service.GenerateShortCode,
	)
	urlHandler := NewURLHandler(urlService, newTestLogger())

	req := httptest.NewRequest(
		http.MethodGet,
		"/doesNotExist",
		nil,
	)

	recorder := httptest.NewRecorder()

	urlHandler.Redirect(recorder, req)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusNotFound,
			recorder.Code,
		)
	}

	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected application/json, got %q", got)
	}

	var response ErrorResponse

	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}

	if response.Error.Code != "URL_NOT_FOUND" {
		t.Errorf(
			"expected error code URL_NOT_FOUND, got %q",
			response.Error.Code,
		)
	}

	if response.Error.Message != "Short URL not found" {
		t.Errorf(
			"unexpected error message: %q",
			response.Error.Message,
		)
	}
}

func TestRedirectMethodNotAllowed(t *testing.T) {
	store := storage.NewMemoryStorage()
	svc := service.NewURLService(
		store,
		service.GenerateShortCode,
	)
	h := NewURLHandler(svc, newTestLogger())

	req := httptest.NewRequest(
		http.MethodPost,
		"/abc123",
		nil,
	)

	rec := httptest.NewRecorder()

	h.Redirect(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusMethodNotAllowed,
			rec.Code,
		)
	}

	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected application/json, got %q", got)
	}

	var response ErrorResponse

	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}

	if response.Error.Code != "METHOD_NOT_ALLOWED" {
		t.Errorf(
			"expected METHOD_NOT_ALLOWED, got %q",
			response.Error.Code,
		)
	}

	if response.Error.Message != "Only GET requests are allowed" {
		t.Errorf("unexpected message: %q", response.Error.Message)
	}
}

func TestShortenInvalidURL(t *testing.T) {
	store := storage.NewMemoryStorage()
	urlService := service.NewURLService(
		store,
		service.GenerateShortCode,
	)
	urlHandler := NewURLHandler(urlService, newTestLogger())

	body := `{"url":"ftp://example.com"}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/shorten",
		strings.NewReader(body),
	)

	recorder := httptest.NewRecorder()

	urlHandler.Shorten(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			recorder.Code,
		)
	}

	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected application/json, got %q", got)
	}

	var response ErrorResponse

	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}

	if response.Error.Code != "INVALID_URL" {
		t.Errorf(
			"expected error code INVALID_URL, got %q",
			response.Error.Code,
		)
	}

	if response.Error.Message != "The provided URL is invalid" {
		t.Errorf(
			"unexpected error message: %q",
			response.Error.Message,
		)
	}
}

type failingStorage struct{}

func (f *failingStorage) Set(
	ctx context.Context,
	code, originalURL string,
) error {
	return errors.New("database unavailable")
}

func (f *failingStorage) Get(
	ctx context.Context,
	code string,
) (string, error) {
	return "", errors.New("database unavailable")
}

func TestRedirectInternalServerError(t *testing.T) {
	store := &failingStorage{}

	svc := service.NewURLService(
		store,
		service.GenerateShortCode,
	)

	urlHandler := NewURLHandler(svc, newTestLogger())

	req := httptest.NewRequest(
		http.MethodGet,
		"/abc123",
		nil,
	)

	recorder := httptest.NewRecorder()

	urlHandler.Redirect(recorder, req)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusInternalServerError,
			recorder.Code,
		)
	}

	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected application/json, got %q", got)
	}

	var response ErrorResponse

	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}

	if response.Error.Code != "INTERNAL_ERROR" {
		t.Errorf(
			"expected error code INTERNAL_ERROR, got %q",
			response.Error.Code,
		)
	}

	if response.Error.Message != "An internal server error occurred" {
		t.Errorf(
			"unexpected error message: %q",
			response.Error.Message,
		)
	}
}

func TestShortenInternalServerError(t *testing.T) {
	store := &failingStorage{}

	svc := service.NewURLService(
		store,
		service.GenerateShortCode,
	)

	urlHandler := NewURLHandler(svc, newTestLogger())

	req := httptest.NewRequest(
		http.MethodPost,
		"/shorten",
		strings.NewReader(`{"url":"https://github.com"}`),
	)

	recorder := httptest.NewRecorder()

	urlHandler.Shorten(recorder, req)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusInternalServerError,
			recorder.Code,
		)
	}

	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected application/json, got %q", got)
	}

	var response ErrorResponse

	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}

	if response.Error.Code != "INTERNAL_ERROR" {
		t.Errorf(
			"expected error code INTERNAL_ERROR, got %q",
			response.Error.Code,
		)
	}

	if response.Error.Message != "An internal server error occurred" {
		t.Errorf(
			"unexpected error message: %q",
			response.Error.Message,
		)
	}

	if strings.Contains(response.Error.Message, "database unavailable") {
		t.Error("internal error must not expose database details")
	}
}

func TestShortenInternalErrorLogsRequestID(t *testing.T) {
	var buffer bytes.Buffer

	logger := slog.New(
		slog.NewJSONHandler(&buffer, nil),
	)

	store := &failingStorage{}

	svc := service.NewURLService(
		store,
		service.GenerateShortCode,
	)

	h := NewURLHandler(svc, logger)

	body := strings.NewReader(`{"url":"https://github.com"}`)

	req := httptest.NewRequest(
		http.MethodPost,
		"/shorten",
		body,
	)

	testRequestID := "test-request-123"

	ctx := requestid.WithContext(req.Context(), testRequestID)
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()

	h.Shorten(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusInternalServerError,
			rec.Code,
		)
	}

	var record map[string]any

	if err := json.Unmarshal(buffer.Bytes(), &record); err != nil {
		t.Fatalf("failed to decode JSON log: %v", err)
	}

	if record["level"] != "ERROR" {
		t.Errorf("expected level ERROR, got %v", record["level"])
	}

	if record["msg"] != "request processing failed" {
		t.Errorf("unexpected log message: %v", record["msg"])
	}

	if record["operation"] != "shorten_url" {
		t.Errorf("expected operation shorten_url, got %v", record["operation"])
	}

	if record["error_category"] != "internal_error" {
		t.Errorf(
			"expected error_category internal_error, got %v",
			record["error_category"],
		)
	}

	if strings.Contains(buffer.String(), "database unavailable") {
		t.Error("raw database error should not appear in application logs")
	}

	if record["request_id"] != testRequestID {
		t.Errorf(
			"expected request_id %q, got %v",
			testRequestID,
			record["request_id"],
		)
	}
}

func TestRedirectInternalErrorLogsRequestID(t *testing.T) {
	var buffer bytes.Buffer

	logger := slog.New(
		slog.NewJSONHandler(&buffer, nil),
	)

	store := &failingStorage{}

	svc := service.NewURLService(
		store,
		service.GenerateShortCode,
	)

	h := NewURLHandler(svc, logger)

	req := httptest.NewRequest(
		http.MethodGet,
		"/abc123",
		nil,
	)

	testRequestID := "test-request-456"

	ctx := requestid.WithContext(req.Context(), testRequestID)
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()

	h.Redirect(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusInternalServerError,
			rec.Code,
		)
	}

	var record map[string]any

	if err := json.Unmarshal(buffer.Bytes(), &record); err != nil {
		t.Fatalf("failed to decode JSON log: %v", err)
	}

	if record["level"] != "ERROR" {
		t.Errorf("expected level ERROR, got %v", record["level"])
	}

	if record["msg"] != "request processing failed" {
		t.Errorf("unexpected log message: %v", record["msg"])
	}

	if record["operation"] != "get_original_url" {
		t.Errorf(
			"expected operation get_original_url, got %v",
			record["operation"],
		)
	}

	if record["error_category"] != "internal_error" {
		t.Errorf(
			"expected error_category internal_error, got %v",
			record["error_category"],
		)
	}

	if strings.Contains(buffer.String(), "database unavailable") {
		t.Error("raw database error should not appear in application logs")
	}

	if record["request_id"] != testRequestID {
		t.Errorf(
			"expected request_id %q, got %v",
			testRequestID,
			record["request_id"],
		)
	}
}

func TestShortenInvalidURLDoesNotLogInternalError(t *testing.T) {
	var buffer bytes.Buffer

	logger := slog.New(
		slog.NewJSONHandler(&buffer, nil),
	)

	store := storage.NewMemoryStorage()

	svc := service.NewURLService(
		store,
		service.GenerateShortCode,
	)

	h := NewURLHandler(svc, logger)

	body := strings.NewReader(`{"url":"hello"}`)

	req := httptest.NewRequest(
		http.MethodPost,
		"/shorten",
		body,
	)

	rec := httptest.NewRecorder()

	h.Shorten(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			rec.Code,
		)
	}

	if buffer.Len() != 0 {
		t.Errorf(
			"expected no application error logs, got: %s",
			buffer.String(),
		)
	}
}

func TestRedirectNotFoundDoesNotLogInternalError(t *testing.T) {
	var buffer bytes.Buffer

	logger := slog.New(
		slog.NewJSONHandler(&buffer, nil),
	)

	store := storage.NewMemoryStorage()

	svc := service.NewURLService(
		store,
		service.GenerateShortCode,
	)

	h := NewURLHandler(svc, logger)

	req := httptest.NewRequest(
		http.MethodGet,
		"/doesNotExist",
		nil,
	)

	rec := httptest.NewRecorder()

	h.Redirect(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusNotFound,
			rec.Code,
		)
	}

	if buffer.Len() != 0 {
		t.Errorf(
			"expected no application error logs, got: %s",
			buffer.String(),
		)
	}
}

func TestHTTPErrorLogsShareRequestID(t *testing.T) {
	var buffer bytes.Buffer

	logger := slog.New(
		slog.NewJSONHandler(&buffer, nil),
	)

	store := &failingStorage{}

	svc := service.NewURLService(
		store,
		service.GenerateShortCode,
	)

	urlHandler := NewURLHandler(svc, logger)
	loggingHandler := middleware.LoggingMiddleware(logger)(
		http.HandlerFunc(urlHandler.Shorten),
	)

	handler := middleware.RequestIDMiddleware(loggingHandler)

	body := strings.NewReader(`{"url":"https://github.com"}`)

	req := httptest.NewRequest(
		http.MethodPost,
		"/shorten",
		body,
	)

	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusInternalServerError,
			rec.Code,
		)
	}

	responseRequestID := rec.Header().Get(middleware.RequestIDHeader)

	if responseRequestID == "" {
		t.Fatal("expected non-empty Request ID response header")
	}

	decoder := json.NewDecoder(&buffer)

	var records []map[string]any

	for {
		var record map[string]any

		err := decoder.Decode(&record)
		if err == io.EOF {
			break
		}

		if err != nil {
			t.Fatalf("failed to decode JSON log: %v", err)
		}

		records = append(records, record)
	}

	if len(records) != 2 {
		t.Fatalf("expected 2 log records, got %d", len(records))
	}

	var applicationErrorFound bool
	var httpCompletionFound bool

	for _, record := range records {
		switch record["msg"] {

		case "request processing failed":
			applicationErrorFound = true

			if record["operation"] != "shorten_url" {
				t.Errorf("unexpected operation: %v", record["operation"])
			}

			if record["level"] != "ERROR" {
				t.Errorf("expected ERROR level, got %v", record["level"])
			}

			if record["request_id"] != responseRequestID {
				t.Errorf(
					"application error Request ID %v does not match response Request ID %q",
					record["request_id"],
					responseRequestID,
				)
			}

		case "HTTP request completed":
			httpCompletionFound = true

			if record["status"] != float64(http.StatusInternalServerError) {
				t.Errorf("expected status 500, got %v", record["status"])
			}

			if record["method"] != http.MethodPost {
				t.Errorf("expected method POST, got %v", record["method"])
			}

			if record["path"] != "/shorten" {
				t.Errorf("expected path /shorten, got %v", record["path"])
			}

			if record["request_id"] != responseRequestID {
				t.Errorf(
					"HTTP log Request ID %v does not match response Request ID %q",
					record["request_id"],
					responseRequestID,
				)
			}
		}
	}

	if !applicationErrorFound {
		t.Error("application error log was not found")
	}

	if !httpCompletionFound {
		t.Error("HTTP completion log was not found")
	}
}

func TestShorten_RequestBodyTooLarge(t *testing.T) {
	oversizedValue := strings.Repeat("a", (1<<20)+1)
	body := `{"url":"https://example.com` + oversizedValue + `"}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/shorten",
		strings.NewReader(body),
	)

	rec := httptest.NewRecorder()

	store := storage.NewMemoryStorage()
	svc := service.NewURLService(store, service.GenerateShortCode)
	h := NewURLHandler(svc, newTestLogger())

	h.Shorten(rec, req)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf(
			"expected status 413, got %d",
			rec.Code,
		)
	}

	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected application/json, got %q", got)
	}

	var response ErrorResponse

	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}

	if response.Error.Code != "REQUEST_BODY_TOO_LARGE" {
		t.Errorf(
			"expected REQUEST_BODY_TOO_LARGE, got %q",
			response.Error.Code,
		)
	}

	if response.Error.Message != "Request body exceeds the maximum allowed size" {
		t.Errorf("unexpected message: %q", response.Error.Message)
	}
}

func TestShorten_RequestBodyWithinLimit(t *testing.T) {
	prefix := `{"url":"https://example.com`
	suffix := `"}`
	paddingLen := (1 << 20) - len(prefix) - len(suffix)

	body := prefix + strings.Repeat("a", paddingLen) + suffix

	req := httptest.NewRequest(
		http.MethodPost,
		"/shorten",
		strings.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()

	store := storage.NewMemoryStorage()
	urlService := service.NewURLService(store, service.GenerateShortCode)
	h := NewURLHandler(urlService, newTestLogger())

	h.Shorten(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusCreated,
			rec.Code,
		)
	}
	contentType := rec.Header().Get("Content-Type")

	if contentType != "application/json" {
		t.Fatalf(
			"expected Content-Type application/json, got %q",
			contentType,
		)
	}
}

func TestShorten_MultipleJSONValues(t *testing.T) {
	body := `{"url":"https://example.com"} {"url":"https://google.com"}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/shorten",
		strings.NewReader(body),
	)

	rec := httptest.NewRecorder()

	store := storage.NewMemoryStorage()
	svc := service.NewURLService(store, service.GenerateShortCode)
	h := NewURLHandler(svc, newTestLogger())

	h.Shorten(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}

	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected application/json, got %q", got)
	}

	var response ErrorResponse

	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}

	if response.Error.Code != "INVALID_REQUEST" {
		t.Errorf(
			"expected INVALID_REQUEST, got %q",
			response.Error.Code,
		)
	}

	if response.Error.Message != "Request body must contain exactly one JSON object" {
		t.Errorf("unexpected message: %q", response.Error.Message)
	}
}

func TestShorten_UnknownJSONField(t *testing.T) {
	body := `{"url":"https://example.com","admin":true}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/shorten",
		strings.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()

	store := storage.NewMemoryStorage()
	urlService := service.NewURLService(store, service.GenerateShortCode)
	h := NewURLHandler(urlService, newTestLogger())

	h.Shorten(rec, req)

	assertAPIErrorResponse(
		t,
		rec,
		http.StatusBadRequest,
		"INVALID_REQUEST",
		"Invalid request body",
	)
}
func TestShorten_MalformedJSON(t *testing.T) {
	body := `{"url":`

	req := httptest.NewRequest(
		http.MethodPost,
		"/shorten",
		strings.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()

	store := storage.NewMemoryStorage()
	urlService := service.NewURLService(store, service.GenerateShortCode)
	h := NewURLHandler(urlService, newTestLogger())

	h.Shorten(rec, req)

	assertAPIErrorResponse(
		t,
		rec,
		http.StatusBadRequest,
		"INVALID_REQUEST",
		"Invalid request body",
	)
}

func TestShortenMethodNotAllowed(t *testing.T) {
	store := storage.NewMemoryStorage()
	svc := service.NewURLService(
		store,
		service.GenerateShortCode,
	)
	h := NewURLHandler(svc, newTestLogger())

	req := httptest.NewRequest(
		http.MethodGet,
		"/shorten",
		nil,
	)

	rec := httptest.NewRecorder()

	h.Shorten(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusMethodNotAllowed,
			rec.Code,
		)
	}

	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected application/json, got %q", got)
	}

	var response ErrorResponse

	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}

	if response.Error.Code != "METHOD_NOT_ALLOWED" {
		t.Errorf(
			"expected METHOD_NOT_ALLOWED, got %q",
			response.Error.Code,
		)
	}

	if response.Error.Message != "Only POST requests are allowed" {
		t.Errorf("unexpected message: %q", response.Error.Message)
	}
}
