
package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/Anku55/url-shortener/internal/requestid"
)

func TestRequestIDMiddleware(t *testing.T) {
	var contextRequestID string
	var contextHasRequestID bool

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		contextRequestID, contextHasRequestID = requestid.FromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	})

	handlerToTest := RequestIDMiddleware(nextHandler)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	handlerToTest.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	headerRequestID := rec.Header().Get(RequestIDHeader)

	if headerRequestID == "" {
		t.Fatalf("expected %s response header to be non-empty, got empty string", RequestIDHeader)
	}

	if !contextHasRequestID {
		t.Fatal("expected request ID to exist in context")
	}

	if contextRequestID != headerRequestID {
		t.Errorf("expected context Request ID %q to match header Request ID %q", contextRequestID, headerRequestID)
	}
}

func TestRequestIDUniqueness(t *testing.T) {
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	handlerToTest := RequestIDMiddleware(nextHandler)

	req1 := httptest.NewRequest(http.MethodGet, "/", nil)
	rec1 := httptest.NewRecorder()
	handlerToTest.ServeHTTP(rec1, req1)

	req2 := httptest.NewRequest(http.MethodGet, "/", nil)
	rec2 := httptest.NewRecorder()
	handlerToTest.ServeHTTP(rec2, req2)

	id1 := rec1.Header().Get(RequestIDHeader)
	id2 := rec2.Header().Get(RequestIDHeader)

	if id1 == "" || id2 == "" {
		t.Fatalf("expected non-empty %s headers, got %q and %q", RequestIDHeader, id1, id2)
	}

	if id1 == id2 {
		t.Errorf("expected unique request IDs across requests, got duplicate %q", id1)
	}
}

func TestRequestIDConcurrentRequests(t *testing.T) {
	const numRequests = 100

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	handlerToTest := RequestIDMiddleware(nextHandler)

	ids := make(chan string, numRequests)
	var wg sync.WaitGroup

	for i := 0; i < numRequests; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			rec := httptest.NewRecorder()

			handlerToTest.ServeHTTP(rec, req)

			ids <- rec.Header().Get(RequestIDHeader)
		}()
	}

	wg.Wait()
	close(ids)

	seen := make(map[string]struct{}, numRequests)

	for id := range ids {
		if id == "" {
			t.Fatal("expected non-empty request ID, got empty string")
		}

		if _, exists := seen[id]; exists {
			t.Fatalf("duplicate request ID generated: %q", id)
		}

		seen[id] = struct{}{}
	}

	if len(seen) != numRequests {
		t.Fatalf("expected %d unique request IDs, got %d", numRequests, len(seen))
	}
}

func TestRequestIDGenerationFailure(t *testing.T) {
	nextHandlerCalled := false

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextHandlerCalled = true
		w.WriteHeader(http.StatusOK)
	})

	failingGenerator := func() (string, error) {
		return "", errors.New("simulated request ID generation failure")
	}

	handlerToTest := requestIDMiddleware(nextHandler, failingGenerator)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	handlerToTest.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected status 500, got %d", rec.Code)
	}

	if nextHandlerCalled {
		t.Error("expected next handler not to be called when ID generation fails")
	}

	if id := rec.Header().Get(RequestIDHeader); id != "" {
		t.Errorf("expected no request ID header, got %q", id)
	}
}
