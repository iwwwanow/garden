package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/iwwwanow/garden/apps/server/internal/application/use-cases"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
	"github.com/iwwwanow/garden/apps/server/internal/infrastructure/presentation/utils"
)

type MeHandler struct {
	me     *usecases.MeUseCase
	update *usecases.UpdateMeUseCase
}

func NewMeHandler(me *usecases.MeUseCase, update *usecases.UpdateMeUseCase) *MeHandler {
	return &MeHandler{me: me, update: update}
}

// Me godoc
// @Summary Get the current user's profile
// @Tags me
// @Produce json
// @Security BearerAuth
// @Success 200 {object} MeResponse "Profile with flowers and seeds"
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 404 {object} ErrorResponse "User not found"
// @Failure 500 {object} ErrorResponse "Failed to load profile"
// @Router /api/me [get]
func (h *MeHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID := utils.UserIDFromCtx(r.Context())
	result, err := h.me.Execute(r.Context(), userID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeError(w, http.StatusNotFound, "user not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to load profile")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// UpdateMe godoc
// @Summary Update the current user's profile
// @Tags me
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body UpdateMeRequest true "Profile fields"
// @Success 200 {object} UserResponse "Updated user"
// @Failure 400 {object} ErrorResponse "Invalid request body"
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 404 {object} ErrorResponse "User not found"
// @Failure 500 {object} ErrorResponse "Failed to update profile"
// @Router /api/me [put]
func (h *MeHandler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	var req UpdateMeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.FirstName = strings.TrimSpace(req.FirstName)
	if req.FirstName == "" {
		writeError(w, http.StatusBadRequest, "first_name is required")
		return
	}
	userID := utils.UserIDFromCtx(r.Context())
	user, err := h.update.Execute(r.Context(), userID, req.FirstName)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeError(w, http.StatusNotFound, "user not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to update profile")
		return
	}
	writeJSON(w, http.StatusOK, user)
}
