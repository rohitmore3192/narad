package server

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/algoiq/narad/ncc/internal/auth"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

type AuthHandler struct {
	svc *auth.Service
}

func NewAuthHandler(svc *auth.Service) *AuthHandler {
	return &AuthHandler{svc: svc}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req auth.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if req.Email == "" || req.Password == "" {
		respond(w, http.StatusBadRequest, map[string]string{"error": "email and password are required"})
		return
	}

	user, err := h.svc.Register(req)
	if err != nil {
		log.Error().Err(err).Str("email", req.Email).Msg("registration failed")
		respond(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	respond(w, http.StatusCreated, map[string]interface{}{
		"data": user,
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req auth.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	ip := auth.GetClientIP(r)
	ua := r.UserAgent()

	resp, err := h.svc.Login(req, ua, ip)
	if err != nil {
		status := http.StatusUnauthorized
		msg := err.Error()
		if strings.Contains(msg, "locked") {
			status = http.StatusTooManyRequests
		}
		if msg == "mfa_required" {
			respond(w, http.StatusUnauthorized, map[string]interface{}{
				"error":      "mfa_required",
				"message":    "MFA code required",
				"mfa_method": "totp",
			})
			return
		}
		respond(w, status, map[string]string{"error": msg})
		return
	}

	respond(w, http.StatusOK, map[string]interface{}{
		"data": resp,
	})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	claims := auth.GetClaims(r)
	if claims == nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	log.Info().Str("user_id", claims.UserID).Msg("user logged out")
	respond(w, http.StatusOK, map[string]string{"message": "logged out"})
}

func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var req auth.RefreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	resp, err := h.svc.RefreshAccessToken(req)
	if err != nil {
		log.Error().Err(err).Msg("token refresh failed")
		respond(w, http.StatusUnauthorized, map[string]string{"error": "invalid refresh token"})
		return
	}

	respond(w, http.StatusOK, map[string]interface{}{
		"data": resp,
	})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims := auth.GetClaims(r)
	if claims == nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	respond(w, http.StatusOK, map[string]interface{}{
		"data": map[string]interface{}{
			"user_id": claims.UserID,
			"email":   claims.Email,
			"role":    claims.Role,
		},
	})
}

func (h *AuthHandler) SetupMFA(w http.ResponseWriter, r *http.Request) {
	claims := auth.GetClaims(r)
	if claims == nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	resp, err := h.svc.SetupMFA(uuid.MustParse(claims.UserID))
	if err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	respond(w, http.StatusOK, map[string]interface{}{"data": resp})
}

func (h *AuthHandler) EnableMFA(w http.ResponseWriter, r *http.Request) {
	claims := auth.GetClaims(r)
	if claims == nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	var req auth.MFAEnableRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	if err := h.svc.EnableMFA(uuid.MustParse(claims.UserID), req.Code, ""); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	respond(w, http.StatusOK, map[string]string{"message": "MFA enabled"})
}
