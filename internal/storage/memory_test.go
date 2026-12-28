package storage

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/Anku55/url-shortener/internal/domain"
)

func TestMemoryStorage_SetAndGet(t *testing.T) {
	storage := NewMemoryStorage()

	err := storage.Set(context.Background(), "abc123", "https://github.com")
	if err != nil {
		t.Fatal(err)
	}

	url, err := storage.Get(context.Background(), "abc123")

	if err != nil {
		t.Fatalf("Get() returned unexpected error: %v", err)
	}

	if url != "https://github.com" {
		t.Fatalf("expected https://github.com, got %s", url)
	}
}

func TestMemoryStorageConcurrentSet(t *testing.T) {
	store := NewMemoryStorage()

	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)

		go func(i int) {
			defer wg.Done()

			code := fmt.Sprintf("code-%d", i)
			url := fmt.Sprintf("https://example.com/%d", i)
			if err := store.Set(context.Background(), code, url); err != nil {
				t.Errorf("failed to insert %s: %v", code, err)
			}
		}(i)
	}

	wg.Wait()
	for i := 0; i < 100; i++ {
		code := fmt.Sprintf("code-%d", i)
		url := fmt.Sprintf("https://example.com/%d", i)
		getURL, err := store.Get(context.Background(), code)
		if err != nil {
			t.Fatalf("expected URL for code %s to exist", code)
		}

		if getURL != url {
			t.Errorf("for code %s: expected %s, got %s", code, url, getURL)
		}
	}
}

func TestMemoryStorageConcurrentReadWrite(t *testing.T) {
	store := NewMemoryStorage()

	var wg sync.WaitGroup

	code := "code-1"
	expectedURL := "https://example.com/1"

	// Insert initial data so readers have something to read.
	if err := store.Set(context.Background(), code, expectedURL); err != nil {
		t.Fatal(err)
	}
	// Launch 50 writers.
	for i := 0; i < 50; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			err := store.Set(context.Background(), code, expectedURL)
			if !errors.Is(err, domain.ErrCodeAlreadyExists) {
				t.Errorf("expected duplicate-code error, got %v", err)
			}
		}()
	}

	// Launch 50 readers.
	for i := 0; i < 50; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			gotURL, err := store.Get(context.Background(), code)

			if err != nil {
				t.Error("expected URL to exist")
				return
			}

			if gotURL != expectedURL {
				t.Errorf("expected %s, got %s", expectedURL, gotURL)
			}
		}()
	}

	// Wait for all 100 goroutines.
	wg.Wait()

	// Verify final state.
	gotURL, err := store.Get(context.Background(), code)

	if err != nil {
		t.Fatal("expected URL to exist after concurrent operations")
	}

	if gotURL != expectedURL {
		t.Errorf("expected %s, got %s", expectedURL, gotURL)
	}
}

func TestMemoryStorageDuplicateCode(t *testing.T) {
	store := NewMemoryStorage()

	err := store.Set(context.Background(), "abc123", "https://github.com")
	if err != nil {
		t.Fatal(err)
	}

	err = store.Set(context.Background(), "abc123", "https://google.com")
	if !errors.Is(err, domain.ErrCodeAlreadyExists) {
		t.Fatalf("expected duplicate-code error, got %v", err)
	}
	getURL, err := store.Get(context.Background(), "abc123")
	if err != nil {
		t.Fatal(err)
	}
	if getURL != "https://github.com" {
		t.Fatalf("expected https://github.com, got %s", getURL)
	}

}

func TestMemoryStorageGetNotFound(t *testing.T) {
	store := NewMemoryStorage()

	_, err := store.Get(context.Background(), "unknown")

	// Your assertions here
	if !errors.Is(err, domain.ErrURLNotFound) {
		t.Fatalf("expected not-found error, got %v", err)
	}
}
