package server

import (
	"encoding/json"
	"net/http"

	"github.com/algoiq/narad/ncc/internal/auth"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

type UserHandler struct {
	repo *auth.Repository
}

func NewUserHandler(repo *auth.Repository) *UserHandler {
	return &UserHandler{repo: repo}
}

func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
	users, err := h.repo.ListUsers()
	if err != nil {
		log.Error().Err(err).Msg("list users")
		respond(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{"data": users})
}

func (h *UserHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid user id"})
		return
	}

	user, err := h.repo.GetUserByID(id)
	if err != nil {
		respond(w, http.StatusNotFound, map[string]string{"error": "user not found"})
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{"data": user})
}

func (h *UserHandler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid user id"})
		return
	}

	var req struct {
		Role string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	validRoles := map[string]bool{
		auth.RoleSuperAdmin: true, auth.RoleAdmin: true, auth.RoleOperator: true,
		auth.RoleDeveloper: true, auth.RoleViewer: true, auth.RoleAuditor: true,
	}
	if !validRoles[req.Role] {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid role"})
		return
	}

	if err := h.repo.UpdateUserRole(id, req.Role); err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "update failed"})
		return
	}

	log.Info().Str("user_id", id.String()).Str("role", req.Role).Msg("user role updated")
	respond(w, http.StatusOK, map[string]string{"message": "role updated"})
}

func (h *UserHandler) Deactivate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid user id"})
		return
	}

	if err := h.repo.DeactivateUser(id); err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "deactivate failed"})
		return
	}

	log.Info().Str("user_id", id.String()).Msg("user deactivated")
	respond(w, http.StatusOK, map[string]string{"message": "user deactivated"})
}

func (h *UserHandler) Activate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid user id"})
		return
	}

	if err := h.repo.ActivateUser(id); err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "activate failed"})
		return
	}

	log.Info().Str("user_id", id.String()).Msg("user activated")
	respond(w, http.StatusOK, map[string]string{"message": "user activated"})
}

func (h *UserHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	claims := auth.GetClaims(r)
	if claims == nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	var req auth.ChangePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		respond(w, http.StatusUnauthorized, map[string]string{"error": "invalid token"})
		return
	}

	user, err := h.repo.GetUserByID(userID)
	if err != nil {
		respond(w, http.StatusUnauthorized, map[string]string{"error": "user not found"})
		return
	}

	if err := auth.VerifyPassword(user.PasswordHash, req.CurrentPassword); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "current password is incorrect"})
		return
	}

	if err := auth.ValidatePassword(req.NewPassword, auth.DefaultPasswordPolicy); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	hash, err := auth.HashPassword(req.NewPassword, auth.DefaultPasswordPolicy.BcryptCost)
	if err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "password update failed"})
		return
	}

	h.repo.ChangePassword(user.ID, hash)

	respond(w, http.StatusOK, map[string]string{"message": "password changed"})
}
