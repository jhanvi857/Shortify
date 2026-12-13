package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/jhanvi857/Shortify/backend/internal/auth"
	"github.com/jhanvi857/Shortify/backend/internal/middleware"
	"github.com/jhanvi857/Shortify/backend/internal/repository"
	"github.com/jhanvi857/Shortify/backend/internal/service"
)

const sessionDuration = 7 * 24 * time.Hour

type AuthHandler struct {
	svc    *service.AuthService
	secret string
}

func NewAuthHandler(svc *service.AuthService, secret string) *AuthHandler {
	return &AuthHandler{svc: svc, secret: secret}
}

type authRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type userResponse struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
}

func (h *AuthHandler) Signup(w http.ResponseWriter, r *http.Request) {
	var req authRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	u, err := h.svc.Signup(req.Username, req.Password)
	switch {
	case errors.Is(err, service.ErrInvalidUsername):
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	case errors.Is(err, service.ErrWeakPassword):
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	case errors.Is(err, repository.ErrUsernameTaken):
		writeJSONError(w, http.StatusConflict, "username is already taken")
		return
	case err != nil:
		writeJSONError(w, http.StatusInternalServerError, "could not create account")
		return
	}

	h.setSessionCookie(w, r, u.ID, u.Username)
	writeJSON(w, http.StatusCreated, userResponse{ID: u.ID, Username: u.Username})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req authRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	u, err := h.svc.Login(req.Username, req.Password)
	if errors.Is(err, service.ErrInvalidCredentials) {
		writeJSONError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "login failed")
		return
	}

	h.setSessionCookie(w, r, u.ID, u.Username)
	writeJSON(w, http.StatusOK, userResponse{ID: u.ID, Username: u.Username})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	w.WriteHeader(http.StatusNoContent)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	writeJSON(w, http.StatusOK, userResponse{ID: u.ID, Username: u.Username})
}

func (h *AuthHandler) setSessionCookie(w http.ResponseWriter, r *http.Request, userID int, username string) {
	token := auth.SignToken(userID, username, h.secret, sessionDuration)
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(sessionDuration.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https",
	})
}
