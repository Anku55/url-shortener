package storage

import (
	"sync"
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

func (m *MemoryStorage) Set(shortCode string, originalURL string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.urls[shortCode] = originalURL
}

func (m *MemoryStorage) Get(shortCode string) (string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	value, exists := m.urls[shortCode]
	if !exists {
		return "", false
	}
	return value, true
}

func (m *MemoryStorage) Exists(shortCode string) bool {
	m.mu.RLock()
    defer m.mu.RUnlock()
	_, exist := m.urls[shortCode]
	if !exist {
		return false
	}
	return true
}
