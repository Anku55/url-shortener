package handler

import (
	"context"
	"net/http"
	"time"
)

type DBPinger interface {
	Ping(ctx context.Context) error
}

type HealthHandler struct {
	pinger DBPinger
}

func NewHealthHandler(pinger DBPinger) *HealthHandler {
	return &HealthHandler{
		pinger: pinger,
	}
}
func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Only GET requests are allowed")
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *HealthHandler) Ready(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(
			w,
			http.StatusMethodNotAllowed,
			"METHOD_NOT_ALLOWED",
			"Only GET requests are allowed",
		)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := h.pinger.Ping(ctx); err != nil {
		writeError(
			w,
			http.StatusServiceUnavailable,
			"SERVICE_UNAVAILABLE",
			"Service is temporarily unavailable",
		)
		return
	}

	w.WriteHeader(http.StatusOK)
}
