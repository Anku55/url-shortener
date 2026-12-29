package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewStatusWriter(t *testing.T) {
	rec := httptest.NewRecorder()

	sw := newStatusWriter(rec)

	if sw.statusCode != http.StatusOK {
		t.Errorf("expected default status 200, got %d", sw.statusCode)
	}

	if sw.wroteHeader {
		t.Error("expected wroteHeader to be false initially")
	}
}

func TestStatusWriterWriteHeader(t *testing.T) {
	rec := httptest.NewRecorder()
	sw := newStatusWriter(rec)

	sw.WriteHeader(http.StatusCreated)

	if sw.statusCode != http.StatusCreated {
		t.Errorf("expected status 201, got %d", sw.statusCode)
	}

	if !sw.wroteHeader {
		t.Error("expected wroteHeader to be true")
	}

	if rec.Code != http.StatusCreated {
		t.Errorf("expected original writer status 201, got %d", rec.Code)
	}
}

func TestStatusWriterWrite(t *testing.T) {
	rec := httptest.NewRecorder()
	sw := newStatusWriter(rec)

	body := []byte("Hello")

	n, err := sw.Write(body)

	if err != nil {
		t.Fatalf("unexpected write error: %v", err)
	}

	if n != len(body) {
		t.Errorf("expected %d bytes written, got %d", len(body), n)
	}

	if sw.statusCode != http.StatusOK {
		t.Errorf("expected implicit status 200, got %d", sw.statusCode)
	}

	if rec.Body.String() != string(body) {
		t.Errorf("expected body %q, got %q", body, rec.Body.String())
	}
}

func TestStatusWriterMultipleWriteHeaderCalls(t *testing.T) {
	rec := httptest.NewRecorder()
	sw := newStatusWriter(rec)

	sw.WriteHeader(http.StatusCreated)
	sw.WriteHeader(http.StatusNotFound)

	if sw.statusCode != http.StatusCreated {
		t.Errorf("expected first status 201 to be preserved, got %d", sw.statusCode)
	}

	if rec.Code != http.StatusCreated {
		t.Errorf("expected original writer status 201, got %d", rec.Code)
	}
}

func TestStatusWriterWriteAfterWriteHeader(t *testing.T) {
	rec := httptest.NewRecorder()
	sw := newStatusWriter(rec)

	sw.WriteHeader(http.StatusCreated)

	_, err := sw.Write([]byte("Created"))
	if err != nil {
		t.Fatalf("unexpected write error: %v", err)
	}

	if sw.statusCode != http.StatusCreated {
		t.Errorf("expected status 201, got %d", sw.statusCode)
	}

	if rec.Body.String() != "Created" {
		t.Errorf("expected body Created, got %q", rec.Body.String())
	}
}
