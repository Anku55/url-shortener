package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/Anku55/url-shortener/internal/domain"
	"github.com/Anku55/url-shortener/internal/requestid"
	"github.com/Anku55/url-shortener/internal/service"
)

type ShortenRequest struct {
	URL string `json:"url"`
}

type ShortenResponse struct {
	ShortURL string `json:"short_url"`
}

type URLHandler struct {
	service *service.URLService
	logger  *slog.Logger
}

func NewURLHandler(
	service *service.URLService,
	logger *slog.Logger,
) *URLHandler {
	if logger == nil {
		logger = slog.Default()
	}

	return &URLHandler{
		service: service,
		logger:  logger,
	}
}

func classifyInternalError(err error) string {
	switch {
	case errors.Is(err, context.Canceled):
		return "context_canceled"
	case errors.Is(err, context.DeadlineExceeded):
		return "deadline_exceeded"
	default:
		return "internal_error"
	}
}

func (h *URLHandler) logInternalError(
	r *http.Request,
	operation string,
	err error,
) {
	attrs := []any{
		"operation", operation,
		"error_category", classifyInternalError(err),
	}

	if id, ok := requestid.FromContext(r.Context()); ok {
		attrs = append(attrs, "request_id", id)
	}

	h.logger.ErrorContext(
		r.Context(),
		"request processing failed",
		attrs...,
	)
}

func (h *URLHandler) Shorten(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ShortenRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	shortCode, err := h.service.ShortenURL(r.Context(), req.URL)

	if err != nil {
		if errors.Is(err, domain.ErrInvalidURL) {
			http.Error(w, "invalid URL", http.StatusBadRequest)
			return
		}

		h.logInternalError(r, "shorten_url", err)

		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	response := ShortenResponse{
		ShortURL: "http://localhost:8080/" + shortCode,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(response)
}

func (h *URLHandler) Redirect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	shortCode := strings.TrimPrefix(r.URL.Path, "/")

	originalURL, err := h.service.GetOriginalURL(r.Context(), shortCode)
	if err != nil {
		if errors.Is(err, domain.ErrURLNotFound) {
			http.Error(w, "short URL not found", http.StatusNotFound)
			return
		}

		h.logInternalError(r, "get_original_url", err)

		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, originalURL, http.StatusFound)
}
