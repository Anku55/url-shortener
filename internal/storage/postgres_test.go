package storage

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/Anku55/url-shortener/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

func setupTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()

	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Fatal("TEST_DATABASE_URL environment variable is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("failed to create connection pool: %v", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Fatalf("failed to ping test database: %v", err)
	}

	t.Cleanup(pool.Close)

	return pool
}

// cleanupURL registers a bounded cleanup operation for a test URL.
func cleanupURL(t *testing.T, pool *pgxpool.Pool, shortCode string) {
	t.Helper()

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		_, err := pool.Exec(
			ctx,
			"DELETE FROM urls WHERE short_code = $1",
			shortCode,
		)
		if err != nil {
			t.Errorf("failed to clean up test record %s: %v", shortCode, err)
		}
	})
}

func TestPostgresStorage_Set(t *testing.T) {
	pool := setupTestDB(t)
	store := NewPostgresStorage(pool)
	ctx := context.Background()

	shortCode := fmt.Sprintf("test_%d", time.Now().UnixNano())
	originalURL := "https://github.com"
	duplicateURL := "https://google.com"

	cleanupURL(t, pool, shortCode)

	err := store.Set(ctx, shortCode, originalURL)
	if err != nil {
		t.Fatalf("expected no error on first insert, got: %v", err)
	}

	err = store.Set(ctx, shortCode, duplicateURL)
	if !errors.Is(err, domain.ErrCodeAlreadyExists) {
		t.Fatalf(
			"expected error %v, got: %v",
			domain.ErrCodeAlreadyExists,
			err,
		)
	}

	gotURL, err := store.Get(ctx, shortCode)
	if err != nil {
		t.Fatalf("expected no error on Get, got: %v", err)
	}

	if gotURL != originalURL {
		t.Fatalf("expected URL %q, got %q", originalURL, gotURL)
	}
}

func TestPostgresStorage_Get(t *testing.T) {
	pool := setupTestDB(t)
	store := NewPostgresStorage(pool)
	ctx := context.Background()

	t.Run("retrieve an existing short code", func(t *testing.T) {
		shortCode := fmt.Sprintf("exist_%d", time.Now().UnixNano())
		originalURL := "https://github.com"

		cleanupURL(t, pool, shortCode)

		err := store.Set(ctx, shortCode, originalURL)
		if err != nil {
			t.Fatalf("expected no error on Set, got: %v", err)
		}

		gotURL, err := store.Get(ctx, shortCode)
		if err != nil {
			t.Fatalf("expected no error on Get, got: %v", err)
		}

		if gotURL != originalURL {
			t.Errorf("expected URL %q, got %q", originalURL, gotURL)
		}
	})

	t.Run("retrieve a nonexistent short code", func(t *testing.T) {
		missingCode := fmt.Sprintf("miss_%d", time.Now().UnixNano())

		gotURL, err := store.Get(ctx, missingCode)
		if !errors.Is(err, domain.ErrURLNotFound) {
			t.Errorf("expected error %v, got %v", domain.ErrURLNotFound, err)
		}

		if gotURL != "" {
			t.Errorf("expected empty URL for missing record, got %q", gotURL)
		}
	})
}

func TestPostgresStorage_DatabaseUnavailable(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	pool, err := pgxpool.New(
		ctx,
		"postgres://postgres:unused@127.0.0.1:1/url_shortener_test?sslmode=disable",
	)
	if err != nil {
		t.Fatalf("failed to create pool: %v", err)
	}
	defer pool.Close()

	store := NewPostgresStorage(pool)

	err = store.Set(ctx, "failure123", "https://github.com")
	if err == nil {
		t.Fatal("expected database error from Set, got nil")
	}

	if errors.Is(err, domain.ErrCodeAlreadyExists) {
		t.Fatal("unexpectedly received ErrCodeAlreadyExists")
	}

	_, err = store.Get(ctx, "failure123")
	if err == nil {
		t.Fatal("expected database error from Get, got nil")
	}

	if errors.Is(err, domain.ErrURLNotFound) {
		t.Fatal("unexpectedly received ErrURLNotFound")
	}
}

func TestPostgresStorage_ContextCancelled(t *testing.T) {
	pool := setupTestDB(t)
	store := NewPostgresStorage(pool)

	shortCode := fmt.Sprintf("test_%d", time.Now().UnixNano())
	originalURL := "https://github.com"

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	t.Run("Set with cancelled context", func(t *testing.T) {
		err := store.Set(ctx, shortCode, originalURL)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected error %v, got: %v", context.Canceled, err)
		}
	})

	t.Run("Get with cancelled context", func(t *testing.T) {
		_, err := store.Get(ctx, shortCode)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected error %v, got: %v", context.Canceled, err)
		}
	})
}

func TestPostgresStorage_ContextTimeout(t *testing.T) {
	pool := setupTestDB(t)
	store := NewPostgresStorage(pool)

	shortCode := fmt.Sprintf("test_%d", time.Now().UnixNano())
	originalURL := "https://github.com"

	ctx, cancel := context.WithTimeout(context.Background(), 0)
	defer cancel()

	t.Run("Set with timed out context", func(t *testing.T) {
		err := store.Set(ctx, shortCode, originalURL)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expected error %v, got: %v", context.DeadlineExceeded, err)
		}
	})

	t.Run("Get with timed out context", func(t *testing.T) {
		_, err := store.Get(ctx, shortCode)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expected error %v, got: %v", context.DeadlineExceeded, err)
		}
	})
}
