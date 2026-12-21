package handlers

import (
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
	get        *usecases.GetHerbariumFlowerUseCase
	visibility *usecases.UpdateHerbariumVisibilityUseCase
}

func NewHerbariumHandler(get *usecases.GetHerbariumFlowerUseCase, visibility *usecases.UpdateHerbariumVisibilityUseCase) *HerbariumHandler {
	return &HerbariumHandler{get: get, visibility: visibility}
}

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

func (h *HerbariumHandler) UpdateVisibility(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid flower id")
		return
	}
	var req struct {
		Hidden bool `json:"hidden"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	userID := utils.UserIDFromCtx(r.Context())
	uf, err := h.visibility.Execute(r.Context(), userID, id, req.Hidden)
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
