package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Anku55/url-shortener/internal/service"
	"github.com/Anku55/url-shortener/internal/storage"
)

func TestRedirect(t *testing.T) {
	store := storage.NewMemoryStorage()
	urlService := service.NewURLService(store, service.GenerateShortCode)
	urlHandler := NewURLHandler(urlService)

	shortCode := "abc123"
	originalURL := "https://github.com"

	store.Set(context.Background(), shortCode, originalURL)

	req := httptest.NewRequest(http.MethodGet, "/abc123", nil)
	recorder := httptest.NewRecorder()

	urlHandler.Redirect(recorder, req)

	if recorder.Code != http.StatusFound {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusFound,
			recorder.Code,
		)
	}

	location := recorder.Header().Get("Location")

	if location != originalURL {
		t.Fatalf(
			"expected location %s, got %s",
			originalURL,
			location,
		)
	}
}

func TestRedirectNotFound(t *testing.T) {
	store := storage.NewMemoryStorage()
	urlService := service.NewURLService(store, service.GenerateShortCode)
	urlHandler := NewURLHandler(urlService)

	req := httptest.NewRequest(http.MethodGet, "/doesNotExist", nil)
	recorder := httptest.NewRecorder()

	urlHandler.Redirect(recorder, req)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusNotFound,
			recorder.Code,
		)
	}
}

func TestRedirectMethodNotAllowed(t *testing.T) {
	store := storage.NewMemoryStorage()
	urlService := service.NewURLService(store, service.GenerateShortCode)
	urlHandler := NewURLHandler(urlService)

	req := httptest.NewRequest(http.MethodPost, "/abc123", nil)
	recorder := httptest.NewRecorder()

	urlHandler.Redirect(recorder, req)

	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusMethodNotAllowed,
			recorder.Code,
		)
	}
}

func TestShortenInvalidURL(t *testing.T) {
	store := storage.NewMemoryStorage()

	urlService := service.NewURLService(
		store,
		service.GenerateShortCode,
	)

	urlHandler := NewURLHandler(urlService)

	body := `{"url":"hello"}`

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
}

type failingStorage struct{}

func (f *failingStorage) Set(ctx context.Context, code, originalURL string) error {
	return errors.New("database unavailable")
}

func (f *failingStorage) Get(ctx context.Context, code string) (string, error) {
	return "", errors.New("database unavailable")
}

func TestRedirectInternalServerError(t *testing.T) {
	// Create fake storage
	store := &failingStorage{}

	// Create URLService and handler
	svc := service.NewURLService(store, service.GenerateShortCode)
	h := NewURLHandler(svc)

	// Create GET request
	req := httptest.NewRequest(http.MethodGet, "/abc123", nil)
	rec := httptest.NewRecorder()

	// Execute handler
	h.Redirect(rec, req)

	// Verify HTTP status
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusInternalServerError,
			rec.Code,
		)
	}
}

func TestShortenInternalServerError(t *testing.T) {
	store := &failingStorage{}
	svc := service.NewURLService(store, service.GenerateShortCode)
	h := NewURLHandler(svc)

	body := strings.NewReader(`{"url":"https://github.com"}`)
	req := httptest.NewRequest(http.MethodPost, "/shorten", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.Shorten(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusInternalServerError,
			rec.Code,
		)
	}
}
