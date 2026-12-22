package service

import (
	"fmt"
	"testing"

	"github.com/Anku55/url-shortener/internal/storage"
)

func TestShortenURL(t *testing.T) {
	store := storage.NewMemoryStorage()
	service := NewURLService(store, GenerateShortCode)

	originalURL := "https://github.com"

	shortCode, err := service.ShortenURL(originalURL)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(shortCode) != 6 {
		t.Fatalf("expected short code length 6, got %d", len(shortCode))
	}

	url, exists := store.Get(shortCode)

	if !exists {
		t.Fatal("expected shortened URL to exist in storage")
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

	store.Set(shortCode, originalURL)

	returnedURL, found := service.GetOriginalURL(shortCode)

	if !found {
		t.Fatal("expected shortened URL to be found")
	}

	if returnedURL != originalURL {
		t.Fatalf("expected %s, got %s", originalURL, returnedURL)
	}
}

func TestGetOriginalURLNotFound(t *testing.T) {
	store := storage.NewMemoryStorage()
	service := NewURLService(store, GenerateShortCode)
	shortCode := "doesNotExist"

	returnedURL, found := service.GetOriginalURL(shortCode)

	if found {
		t.Fatal("expected short code not to be found")
	}

	if returnedURL != "" {
		t.Fatalf("expected empty URL, got %s", returnedURL)
	}
}

func TestShortenURLInvalidURL(t *testing.T) {
	store := storage.NewMemoryStorage()
	service := NewURLService(store, GenerateShortCode)
	invalidURL := "ftp://example.com "

	shortCode, err := service.ShortenURL(invalidURL)

	if err == nil {
		t.Fatal("expected an error for invalid URL")
	}

	if shortCode != "" {
		t.Fatalf("expected empty short code, got %s", shortCode)
	}
}

func TestShortenURLCollision(t *testing.T) {

	store := storage.NewMemoryStorage()

	// Prepopulate storage with an existing short code
	store.Set("abc123", "https://google.com")

	// Fake generator returns collision first, then a new code
	generator := fakeGenerator([]string{"abc123", "xyz789"})

	service := NewURLService(store, generator)

	// Shorten a different URL
	originalURL := "https://github.com"

	shortCode, err := service.ShortenURL(originalURL)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify that a new code was generated
	if shortCode != "xyz789" {
		t.Fatalf("expected xyz789, got %s", shortCode)
	}

	// Verify existing mapping was not overwritten
	existingURL, exists := store.Get("abc123")

	if !exists {
		t.Fatal("expected existing short code to exist")
	}

	if existingURL != "https://google.com" {
		t.Fatalf("existing mapping was overwritten: got %s", existingURL)
	}

	// Verify new mapping was stored
	newURL, exists := store.Get("xyz789")

	if !exists {
		t.Fatal("expected new short code to exist")
	}

	if newURL != originalURL {
		t.Fatalf("expected %s, got %s", originalURL, newURL)
	}
}

func fakeGenerator(codes []string) func(int) (string, error) {
	index := 0

	return func(length int) (string, error) {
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
		store.Set(code, "https://google.com")
	}

	// Generator returns a collision on every attempt
	generator := fakeGenerator(existingCodes)

	service := NewURLService(store, generator)

	// Attempt to shorten a new URL
	shortCode, err := service.ShortenURL("https://github.com")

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
		originalURL, exists := store.Get(code)

		if !exists {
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

func (s *trackingStorage) Set(code, originalURL string) {
	s.setCalls++
	s.Storage.Set(code, originalURL)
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

	shortCode, err := service.ShortenURL(originalURL)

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
