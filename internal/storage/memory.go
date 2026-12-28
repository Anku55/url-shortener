package storage

import (
	"context"
	"sync"

	"github.com/Anku55/url-shortener/internal/domain"
)

type MemoryStorage struct {
	mu   sync.RWMutex
	urls map[string]string
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		urls: make(map[string]string),
	}
}

func (m *MemoryStorage) Set(ctx context.Context, shortCode string, originalURL string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}

	if _, exists := m.urls[shortCode]; exists {
		return domain.ErrCodeAlreadyExists
	}

	m.urls[shortCode] = originalURL
	return nil

}

func (m *MemoryStorage) Get(
	ctx context.Context,
	shortCode string,
) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	if err := ctx.Err(); err != nil {
		return "", err
	}

	value, exists := m.urls[shortCode]
	if !exists {
		return "", domain.ErrURLNotFound
	}

	return value, nil
}
