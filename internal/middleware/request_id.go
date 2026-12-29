package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"

	"github.com/Anku55/url-shortener/internal/requestid"
)

const RequestIDHeader = "X-Request-ID"

func generateRequestID() (string, error) {
	var id [16]byte

	if _, err := rand.Read(id[:]); err != nil {
		return "", err
	}

	return hex.EncodeToString(id[:]), nil
}

// Public middleware constructor.
// Production uses the real request ID generator.
func RequestIDMiddleware(next http.Handler) http.Handler {
	return requestIDMiddleware(next, generateRequestID)
}

// Private middleware implementation.
// The generator is injected as a dependency.
func requestIDMiddleware(
	next http.Handler,
	generateID func() (string, error),
) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID, err := generateID()
		if err != nil {
			http.Error(
				w,
				"Internal Server Error",
				http.StatusInternalServerError,
			)
			return
		}

		ctx := requestid.WithContext(r.Context(), requestID)
		r = r.WithContext(ctx)

		w.Header().Set(RequestIDHeader, requestID)

		next.ServeHTTP(w, r)
	})
}
