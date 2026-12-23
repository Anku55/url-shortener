package storage

import (
	"fmt"
	"sync"
	"testing"
)

func TestMemoryStorage_SetAndGet(t *testing.T) {
	storage := NewMemoryStorage()

	storage.Set("abc123", "https://github.com")

	url, exists := storage.Get("abc123")

	if !exists {
		t.Fatal("expected URL to exist")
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
			store.Set(code, url)

		}(i)

	}

	wg.Wait()
	for i := 0; i < 100; i++ {
		code := fmt.Sprintf("code-%d", i)
		url := fmt.Sprintf("https://example.com/%d", i)
		getUrl, exists := store.Get(code)
		if !exists {
			t.Fatalf("expected URL for code %s to exist", code)
		}

		if getUrl != url {
			t.Errorf("for code %s: expected %s, got %s", code, url, getUrl)
		}
	}

	
}


func TestMemoryStorageConcurrentReadWrite(t *testing.T) {
    store := NewMemoryStorage()

    var wg sync.WaitGroup

    code := "code-1"
    expectedURL := "https://example.com/1"

    // Insert initial data so readers have something to read.
    store.Set(code, expectedURL)

    // Launch 50 writers.
    for i := 0; i < 50; i++ {
        wg.Add(1)

        go func() {
            defer wg.Done()

            store.Set(code, expectedURL)
        }()
    }

    // Launch 50 readers.
    for i := 0; i < 50; i++ {
        wg.Add(1)

        go func() {
            defer wg.Done()

            gotURL, exists := store.Get(code)

            if !exists {
                t.Error("expected URL to exist")
                return
            }

            if gotURL != expectedURL {
                t.Errorf("expected %s, got %s", expectedURL, gotURL)
            }

            if !store.Exists(code) {
                t.Error("expected short code to exist")
            }
        }()
    }

    // Wait for all 100 goroutines.
    wg.Wait()

    // Verify final state.
    gotURL, exists := store.Get(code)

    if !exists {
        t.Fatal("expected URL to exist after concurrent operations")
    }

    if gotURL != expectedURL {
        t.Errorf("expected %s, got %s", expectedURL, gotURL)
    }
}
