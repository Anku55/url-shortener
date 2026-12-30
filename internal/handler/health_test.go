package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakeDBPinger struct {
	err       error
	block     bool
	pingCalls int
}

func (f *fakeDBPinger) Ping(ctx context.Context) error {
	f.pingCalls++
	if f.block {
		<-ctx.Done()
		return ctx.Err()
	}
	return f.err
}

func TestHealth_GET(t *testing.T) {
	h := NewHealthHandler(&fakeDBPinger{})

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	h.Health(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestHealth_NonGET(t *testing.T) {
	h := NewHealthHandler(&fakeDBPinger{})

	req := httptest.NewRequest(http.MethodPost, "/health", nil)
	rec := httptest.NewRecorder()

	h.Health(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status %d, got %d", http.StatusMethodNotAllowed, rec.Code)
	}
}

func TestReady_DBAvailable(t *testing.T) {
	h := NewHealthHandler(&fakeDBPinger{err: nil})

	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	rec := httptest.NewRecorder()

	h.Ready(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestReady_DBUnavailable(t *testing.T) {
	h := NewHealthHandler(&fakeDBPinger{err: errors.New("db connection failed")})

	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	rec := httptest.NewRecorder()

	h.Ready(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected status %d, got %d", http.StatusServiceUnavailable, rec.Code)
	}
}

func TestReady_NonGET(t *testing.T) {
	h := NewHealthHandler(&fakeDBPinger{})

	req := httptest.NewRequest(http.MethodPost, "/ready", nil)
	rec := httptest.NewRecorder()

	h.Ready(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status %d, got %d", http.StatusMethodNotAllowed, rec.Code)
	}
}
func TestReady_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	cancel()

	req := httptest.NewRequest(http.MethodGet, "/ready", nil).WithContext(ctx)
	rec := httptest.NewRecorder()

	h := NewHealthHandler(&fakeDBPinger{block: true})

	h.Ready(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected status %d, got %d", http.StatusServiceUnavailable, rec.Code)
	}
}
func TestReady_PingTimeout(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	rec := httptest.NewRecorder()

	h := NewHealthHandler(&fakeDBPinger{block: true})

	h.Ready(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected status %d, got %d", http.StatusServiceUnavailable, rec.Code)
	}
}

func TestHealth_DoesNotPingDatabase(t *testing.T) {
	pinger := &fakeDBPinger{}
	h := NewHealthHandler(pinger)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	h.Health(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if pinger.pingCalls != 0 {
		t.Fatalf("expected 0 Ping calls, got %d", pinger.pingCalls)
	}
}
func TestReady_PingsDatabase(t *testing.T) {
	pinger := &fakeDBPinger{}
	h := NewHealthHandler(pinger)

	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	rec := httptest.NewRecorder()

	h.Ready(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if pinger.pingCalls != 1 {
		t.Fatalf("expected 1 Ping call, got %d", pinger.pingCalls)
	}
}
