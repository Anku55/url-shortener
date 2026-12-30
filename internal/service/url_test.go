package service

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/Anku55/url-shortener/internal/domain"
	"github.com/Anku55/url-shortener/internal/storage"
)

func TestShortenURL(t *testing.T) {
	store := storage.NewMemoryStorage()
	service := NewURLService(store, GenerateShortCode)

	originalURL := "https://github.com"

	shortCode, err := service.ShortenURL(context.Background(), originalURL)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(shortCode) != 6 {
		t.Fatalf("expected short code length 6, got %d", len(shortCode))
	}

	url, exists := store.Get(context.Background(), shortCode)

	if exists != nil {
		t.Fatalf("expected shortened URL to exist: %v", exists)
	}

	if url != originalURL {
		t.Fatalf("expected %s, got %s", originalURL, url)
	}
}

func TestGetOriginalURL(t *testing.T) {
	store := storage.NewMemoryStorage()
	service := NewURLService(store, GenerateShortCode)
	shortCode := "abc123"
	originalURL := "http://github.com"

	err := store.Set(context.Background(), shortCode, originalURL)
	if err != nil {
		t.Fatalf("failed to insert URL: %v", err)

	}

	returnedURL, found := service.GetOriginalURL(context.Background(), shortCode)

	if found != nil {
		t.Fatalf("expected shortened URL to be found, got: %v", found)
	}

	if returnedURL != originalURL {
		t.Fatalf("expected %s, got %s", originalURL, returnedURL)
	}
}

func TestGetOriginalURLNotFound(t *testing.T) {
	store := storage.NewMemoryStorage()
	service := NewURLService(store, GenerateShortCode)
	shortCode := "doesNotExist"

	returnedURL, found := service.GetOriginalURL(context.Background(), shortCode)

	if !errors.Is(found, domain.ErrURLNotFound) {
		t.Fatalf("expected not-found error, got %v", found)
	}

	if returnedURL != "" {
		t.Fatalf("expected empty URL, got %s", returnedURL)
	}
}

func TestShortenURLInvalidURL(t *testing.T) {
	store := storage.NewMemoryStorage()
	service := NewURLService(store, GenerateShortCode)

	invalidURL := "ftp://example.com "

	shortCode, err := service.ShortenURL(
		context.Background(),
		invalidURL,
	)

	if err == nil {
		t.Fatal("expected an error for invalid URL")
	}

	if !errors.Is(err, domain.ErrInvalidURL) {
		t.Fatalf("expected ErrInvalidURL, got %v", err)
	}

	if shortCode != "" {
		t.Fatalf("expected empty short code, got %s", shortCode)
	}
}

func TestShortenURLCollision(t *testing.T) {

	store := storage.NewMemoryStorage()

	if err := store.Set(context.Background(), "abc123", "https://google.com"); err != nil {
		t.Fatalf("failed to prepopulate storage: %v", err)
	}
	generator := fakeGenerator([]string{"abc123", "xyz789"})

	service := NewURLService(store, generator)

	originalURL := "https://github.com"

	shortCode, err := service.ShortenURL(context.Background(), originalURL)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if shortCode != "xyz789" {
		t.Fatalf("expected xyz789, got %s", shortCode)
	}

	existingURL, exists := store.Get(context.Background(), "abc123")

	if exists != nil {
		t.Fatal("expected existing short code to exist")
	}

	if existingURL != "https://google.com" {
		t.Fatalf("existing mapping was overwritten: got %s", existingURL)
	}

	newURL, exists := store.Get(context.Background(), "xyz789")

	if exists != nil {
		t.Fatal("expected new short code to exist")
	}

	if newURL != originalURL {
		t.Fatalf("expected %s, got %s", originalURL, newURL)
	}
}

func fakeGenerator(codes []string) func(int) (string, error) {
	index := 0

	return func(length int) (string, error) {
		if index >= len(codes) {
			return "", fmt.Errorf("fake generator exhausted")
		}

		code := codes[index]
		index++

		return code, nil
	}
}

func TestShortenURLMaxRetries(t *testing.T) {

	store := storage.NewMemoryStorage()

	// Prepopulate storage with five existing short codes
	existingCodes := []string{
		"abc123",
		"def456",
		"ghi789",
		"jkl012",
		"mno345",
	}

	for _, code := range existingCodes {
		if err := store.Set(context.Background(), code, "https://google.com"); err != nil {
			t.Fatalf("failed to prepopulate storage: %v", err)
		}
	}

	// Generator returns a collision on every attempt
	generator := fakeGenerator(existingCodes)

	service := NewURLService(store, generator)

	// Attempt to shorten a new URL
	shortCode, err := service.ShortenURL(context.Background(), "https://github.com")

	// Verify that an error is returned
	if err == nil {
		t.Fatal("expected error after maximum retries")
	}

	// Verify that no short code is returned
	if shortCode != "" {
		t.Fatalf("expected empty short code, got %s", shortCode)
	}

	// Verify that existing mappings remain unchanged
	for _, code := range existingCodes {
		originalURL, exists := store.Get(context.Background(), code)

		if exists != nil {
			t.Fatalf("expected %s to exist in storage", code)
		}

		if originalURL != "https://google.com" {
			t.Fatalf("existing mapping was overwritten for %s", code)
		}
	}
}

type trackingStorage struct {
	Storage
	setCalls int
}

func (s *trackingStorage) Set(
	ctx context.Context,
	code string,
	originalURL string,
) error {
	s.setCalls++
	return s.Storage.Set(ctx, code, originalURL)
}

func TestShortenURLGeneratorFailure(t *testing.T) {

	baseStore := storage.NewMemoryStorage()

	store := &trackingStorage{
		Storage: baseStore,
	}

	failingGenerator := func(length int) (string, error) {
		return "", fmt.Errorf("random generator failed")
	}

	service := NewURLService(store, failingGenerator)
	originalURL := "https://github.com"

	shortCode, err := service.ShortenURL(context.Background(), originalURL)

	if err == nil {
		t.Fatal("expected generator error")
	}

	if shortCode != "" {
		t.Fatalf("expected empty short code, got %s", shortCode)
	}

	if store.setCalls != 0 {
		t.Fatalf("expected 0 storage writes, got %d", store.setCalls)
	}
}

func TestShortenURLMalformedURL(t *testing.T) {
	store := storage.NewMemoryStorage()
	service := NewURLService(store, GenerateShortCode)

	invalidURL := "https://[::1"

	shortCode, err := service.ShortenURL(
		context.Background(),
		invalidURL,
	)

	if err == nil {
		t.Fatal("expected an error for malformed URL")
	}

	if !errors.Is(err, domain.ErrInvalidURL) {
		t.Fatalf(
			"expected ErrInvalidURL, got %v",
			err,
		)
	}

	if shortCode != "" {
		t.Fatalf(
			"expected empty short code, got %s",
			shortCode,
		)
	}
}
func TestShortenURLMissingScheme(t *testing.T) {
	store := storage.NewMemoryStorage()
	service := NewURLService(store, GenerateShortCode)

	_, err := service.ShortenURL(
		context.Background(),
		"example.com",
	)

	if !errors.Is(err, domain.ErrInvalidURL) {
		t.Fatalf("expected ErrInvalidURL, got %v", err)
	}
}
func TestShortenURLUppercaseScheme(t *testing.T) {
	store := storage.NewMemoryStorage()
	service := NewURLService(store, GenerateShortCode)

	_, err := service.ShortenURL(
		context.Background(),
		"HTTPS://example.com",
	)

	if err != nil {
		t.Fatalf("expected uppercase HTTPS scheme to be accepted, got %v", err)
	}
}
func TestShortenURLMissingHost(t *testing.T) {
	store := storage.NewMemoryStorage()
	service := NewURLService(store, GenerateShortCode)

	_, err := service.ShortenURL(
		context.Background(),
		"https://",
	)

	if !errors.Is(err, domain.ErrInvalidURL) {
		t.Fatalf("expected ErrInvalidURL, got %v", err)
	}
}

func TestShortenURLInvalidPort(t *testing.T) {
	store := storage.NewMemoryStorage()
	service := NewURLService(store, GenerateShortCode)

	_, err := service.ShortenURL(
		context.Background(),
		"https://example.com:abc",
	)

	if !errors.Is(err, domain.ErrInvalidURL) {
		t.Fatalf("expected ErrInvalidURL, got %v", err)
	}

}

func TestShortenURLPortOutOfRange(t *testing.T) {
	store := storage.NewMemoryStorage()
	service := NewURLService(store, GenerateShortCode)

	_, err := service.ShortenURL(
		context.Background(),
		"https://example.com:65536",
	)

	if !errors.Is(err, domain.ErrInvalidURL) {
		t.Fatalf("expected ErrInvalidURL, got %v", err)
	}
}

func TestShortenURLMaximumValidPort(t *testing.T) {
	store := storage.NewMemoryStorage()
	service := NewURLService(store, GenerateShortCode)

	_, err := service.ShortenURL(
		context.Background(),
		"https://example.com:65535",
	)

	if err != nil {
		t.Fatalf("expected valid port to be accepted, got %v", err)
	}
}
func TestShortenURLEmptyHostnameWithPort(t *testing.T) {
	store := storage.NewMemoryStorage()
	service := NewURLService(store, GenerateShortCode)

	_, err := service.ShortenURL(
		context.Background(),
		"https://:8080",
	)

	if !errors.Is(err, domain.ErrInvalidURL) {
		t.Fatalf("expected ErrInvalidURL, got %v", err)
	}
}
func TestShortenURLEmptyPort(t *testing.T) {
	store := storage.NewMemoryStorage()
	service := NewURLService(store, GenerateShortCode)

	_, err := service.ShortenURL(
		context.Background(),
		"https://example.com:",
	)

	if !errors.Is(err, domain.ErrInvalidURL) {
		t.Fatalf("expected ErrInvalidURL, got %v", err)
	}
}
