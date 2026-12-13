package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/jhanvi857/Shortify/backend/internal/middleware"
	"github.com/jhanvi857/Shortify/backend/internal/model"
	"github.com/jhanvi857/Shortify/backend/internal/repository"
	"github.com/jhanvi857/Shortify/backend/internal/service"
)

type URLHandler struct {
	svc *service.URLService
}

func NewURLHandler(svc *service.URLService) *URLHandler {
	return &URLHandler{svc: svc}
}

type shortenRequest struct {
	URL         string `json:"url"`
	CustomAlias string `json:"custom_alias"`
	Expiry      string `json:"expiry"`
}

type urlResponse struct {
	ShortCode string     `json:"short_code"`
	ShortURL  string     `json:"short_url"`
	LongURL   string     `json:"long_url"`
	CreatedAt time.Time  `json:"created_at"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

func (h *URLHandler) Shorten(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "please log in or sign up to shorten URLs")
		return
	}

	var req shortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	u, err := h.svc.Shorten(req.URL, req.CustomAlias, req.Expiry, user.ID)
	switch {
	case errors.Is(err, service.ErrInvalidURL):
		writeJSONError(w, http.StatusBadRequest, "please enter a valid http or https URL")
		return
	case errors.Is(err, service.ErrInvalidAlias):
		writeJSONError(w, http.StatusBadRequest, "custom alias may only contain letters, numbers, hyphens, and underscores")
		return
	case errors.Is(err, service.ErrInvalidExpiry):
		writeJSONError(w, http.StatusBadRequest, "invalid expiry option")
		return
	case errors.Is(err, service.ErrAliasTaken):
		writeJSONError(w, http.StatusConflict, "that custom alias is already in use")
		return
	case err != nil:
		log.Printf("shorten error: %v", err)
		writeJSONError(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	writeJSON(w, http.StatusCreated, toURLResponse(r, u))
}

func (h *URLHandler) List(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "please log in or sign up to view your links")
		return
	}

	urls, err := h.svc.ListByUser(user.ID)
	if err != nil {
		log.Printf("list urls error: %v", err)
		writeJSONError(w, http.StatusInternalServerError, "failed to load links")
		return
	}

	resp := make([]urlResponse, 0, len(urls))
	for _, u := range urls {
		resp = append(resp, toURLResponse(r, u))
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *URLHandler) Delete(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "please log in to manage your links")
		return
	}

	code := r.PathValue("code")
	err := h.svc.DeleteForUser(code, user.ID)
	if errors.Is(err, repository.ErrNotFound) {
		writeJSONError(w, http.StatusNotFound, "link not found")
		return
	}
	if err != nil {
		log.Printf("delete url error: %v", err)
		writeJSONError(w, http.StatusInternalServerError, "failed to delete link")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *URLHandler) ClearAll(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "please log in to manage your links")
		return
	}

	if err := h.svc.ClearAllForUser(user.ID); err != nil {
		log.Printf("clear urls error: %v", err)
		writeJSONError(w, http.StatusInternalServerError, "failed to clear links")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *URLHandler) Redirect(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")

	u, err := h.svc.Resolve(code)
	if errors.Is(err, repository.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if errors.Is(err, service.ErrExpired) {
		http.Error(w, "This short link has expired.", http.StatusGone)
		return
	}
	if err != nil {
		log.Printf("redirect error: %v", err)
		http.Error(w, "something went wrong", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, u.LongURL, http.StatusFound) // 302
}

func toURLResponse(r *http.Request, u *model.URL) urlResponse {
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	return urlResponse{
		ShortCode: u.ShortCode,
		ShortURL:  scheme + "://" + r.Host + "/" + u.ShortCode,
		LongURL:   u.LongURL,
		CreatedAt: u.CreatedAt,
		ExpiresAt: u.ExpiresAt,
	}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
