package http

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/Koval-Dmitrii/links-shortener/internal/apperrors"
	"github.com/Koval-Dmitrii/links-shortener/internal/usecase/link"
)

type Handler struct {
	service *link.Service
}

type shortenRequest struct {
	URL string `json:"url"`
}

type shortenResponse struct {
	Code     string `json:"code"`
	ShortURL string `json:"short_url"`
}

type resolveResponse struct {
	URL string `json:"url"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func NewHandler(service *link.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/v1/shorten", h.handleShorten)
	mux.HandleFunc("GET /api/v1/resolve", h.handleResolve)
	mux.HandleFunc("GET /{code}", h.handleRedirect)

	return mux
}

func (h *Handler) handleShorten(w http.ResponseWriter, r *http.Request) {
	var request shortenRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		h.writeError(w, http.StatusBadRequest, apperrors.ErrInvalidInputBody)
		return
	}

	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		h.writeError(w, http.StatusBadRequest, apperrors.ErrInvalidInputBody)
		return
	}

	result, err := h.service.Shorten(r.Context(), request.URL)
	if err != nil {
		h.writeByError(w, err)
		return
	}

	h.writeJSON(w, http.StatusOK, shortenResponse{
		Code:     result.Code,
		ShortURL: result.ShortURL,
	})
}

func (h *Handler) handleResolve(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimSpace(r.URL.Query().Get("code"))

	if code == "" {
		h.writeError(w, http.StatusBadRequest, apperrors.ErrInvalidCode)
		return
	}

	originalURL, err := h.service.Resolve(r.Context(), code)
	if err != nil {
		h.writeByError(w, err)
		return
	}

	h.writeJSON(w, http.StatusOK, resolveResponse{URL: originalURL})
}

func (h *Handler) handleRedirect(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimSpace(r.PathValue("code"))

	if code == "" {
		http.NotFound(w, r)
		return
	}

	originalURL, err := h.service.Resolve(r.Context(), code)
	if err != nil {
		if errors.Is(err, apperrors.ErrLinkNotFound) || errors.Is(err, apperrors.ErrInvalidCode) {
			http.NotFound(w, r)
			return
		}
		h.writeError(w, http.StatusInternalServerError, err)
		return
	}

	http.Redirect(w, r, originalURL, http.StatusFound)
}

func (h *Handler) writeByError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, apperrors.ErrInvalidURL), errors.Is(err, apperrors.ErrInvalidCode), errors.Is(err, apperrors.ErrInvalidInputBody):
		h.writeError(w, http.StatusBadRequest, err)

	case errors.Is(err, apperrors.ErrLinkNotFound):
		h.writeError(w, http.StatusNotFound, err)

	default:
		h.writeError(w, http.StatusInternalServerError, err)
	}
}

func (h *Handler) writeError(w http.ResponseWriter, status int, err error) {
	h.writeJSON(w, status, errorResponse{Error: err.Error()})
}

func (h *Handler) writeJSON(w http.ResponseWriter, status int, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		fallback, marshalErr := json.Marshal(errorResponse{Error: "internal server error"})
		if marshalErr != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write(fallback)
		_, _ = w.Write([]byte("\n"))
		return
	}

	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(status)

	_, _ = w.Write(data)
	_, _ = w.Write([]byte("\n"))
}
