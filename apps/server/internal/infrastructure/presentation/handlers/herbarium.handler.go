package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/iwwwanow/garden/apps/server/internal/application/use-cases"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
	"github.com/iwwwanow/garden/apps/server/internal/infrastructure/presentation/utils"
)

type HerbariumHandler struct {
	get         *usecases.GetHerbariumFlowerUseCase
	visibility  *usecases.UpdateHerbariumVisibilityUseCase
	coordinator *usecases.WorldCoordinator
}

func NewHerbariumHandler(get *usecases.GetHerbariumFlowerUseCase, visibility *usecases.UpdateHerbariumVisibilityUseCase, coordinator *usecases.WorldCoordinator) *HerbariumHandler {
	return &HerbariumHandler{get: get, visibility: visibility, coordinator: coordinator}
}

// Get godoc
// @Summary Get a herbarium flower
// @Tags herbarium
// @Produce json
// @Security BearerAuth
// @Param id path int true "User flower ID"
// @Success 200 {object} UserFlowerResponse "Herbarium flower"
// @Failure 400 {object} ErrorResponse "Invalid flower id"
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 404 {object} ErrorResponse "Flower not found"
// @Failure 500 {object} ErrorResponse "Failed to load flower"
// @Router /api/herbarium/{id} [get]
func (h *HerbariumHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid flower id")
		return
	}
	viewerID := utils.UserIDFromCtx(r.Context())
	uf, err := h.get.Execute(r.Context(), id, viewerID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeError(w, http.StatusNotFound, "flower not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to load flower")
		return
	}
	writeJSON(w, http.StatusOK, uf)
}

// UpdateVisibility godoc
// @Summary Show or hide a dried flower in the herbarium
// @Tags herbarium
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "User flower ID"
// @Param request body UpdateVisibilityRequest true "Visibility setting"
// @Success 200 {object} UserFlowerResponse "Updated flower"
// @Failure 400 {object} ErrorResponse "Invalid request body"
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 403 {object} ErrorResponse "Not the flower owner"
// @Failure 404 {object} ErrorResponse "Flower not found"
// @Failure 422 {object} ErrorResponse "Flower is not dried"
// @Failure 500 {object} ErrorResponse "Failed to update visibility"
// @Router /api/herbarium/{id}/visibility [patch]
func (h *HerbariumHandler) UpdateVisibility(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid flower id")
		return
	}
	var req UpdateVisibilityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	userID := utils.UserIDFromCtx(r.Context())
	var uf *domain.UserFlower
	err = h.coordinator.Mutate(r.Context(), func(ctx context.Context) error {
		var err error
		uf, err = h.visibility.Execute(ctx, userID, id, req.Hidden)
		return err
	})
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			writeError(w, http.StatusNotFound, "flower not found")
		case errors.Is(err, domain.ErrForbidden):
			writeError(w, http.StatusForbidden, err.Error())
		case errors.Is(err, domain.ErrFlowerNotDried):
			writeError(w, http.StatusUnprocessableEntity, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "failed to update visibility")
		}
		return
	}
	writeJSON(w, http.StatusOK, uf)
}
