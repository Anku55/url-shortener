package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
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

const maxRequestBodySize = 1 << 20

func (h *URLHandler) Shorten(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(
			w,
			http.StatusMethodNotAllowed,
			"METHOD_NOT_ALLOWED",
			"Only POST requests are allowed",
		)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodySize)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var req ShortenRequest

	err := decoder.Decode(&req)
	if err != nil {
		var maxBytesErr *http.MaxBytesError

		if errors.As(err, &maxBytesErr) {
			writeError(
				w,
				http.StatusRequestEntityTooLarge,
				"REQUEST_BODY_TOO_LARGE",
				"Request body exceeds the maximum allowed size",
			)
			return
		}

		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_REQUEST",
			"Invalid request body",
		)
		return
	}

	err = decoder.Decode(&struct{}{})

	if err != io.EOF {
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_REQUEST",
			"Request body must contain exactly one JSON object",
		)
		return
	}

	shortCode, err := h.service.ShortenURL(r.Context(), req.URL)

	if err != nil {
		if errors.Is(err, domain.ErrInvalidURL) {
			writeError(
				w,
				http.StatusBadRequest,
				"INVALID_URL",
				"The provided URL is invalid",
			)
			return
		}

		h.logInternalError(r, "shorten_url", err)

		writeError(
			w,
			http.StatusInternalServerError,
			"INTERNAL_ERROR",
			"An internal server error occurred",
		)
		return
	}

	response := ShortenResponse{
		ShortURL: "http://localhost:8080/" + shortCode,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		h.logger.ErrorContext(
			r.Context(),
			"failed to encode shorten response",
			"error", err,
		)
	}
}

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	Error APIError `json:"error"`
}

func writeError(
	w http.ResponseWriter,
	status int,
	code string,
	message string,
) {
	response := ErrorResponse{
		Error: APIError{
			Code:    code,
			Message: message,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	json.NewEncoder(w).Encode(response)
}

func (h *URLHandler) Redirect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(
			w,
			http.StatusMethodNotAllowed,
			"METHOD_NOT_ALLOWED",
			"Only GET requests are allowed",
		)
		return
	}

	shortCode := strings.TrimPrefix(r.URL.Path, "/")

	originalURL, err := h.service.GetOriginalURL(r.Context(), shortCode)
	if err != nil {
		if errors.Is(err, domain.ErrURLNotFound) {
			writeError(
				w,
				http.StatusNotFound,
				"URL_NOT_FOUND",
				"Short URL not found",
			)
			return
		}

		h.logInternalError(r, "get_original_url", err)

		writeError(
			w,
			http.StatusInternalServerError,
			"INTERNAL_ERROR",
			"An internal server error occurred",
		)
		return
	}
	http.Redirect(w, r, originalURL, http.StatusFound)
}
