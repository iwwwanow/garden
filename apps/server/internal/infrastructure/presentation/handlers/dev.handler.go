package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/iwwwanow/garden/apps/server/internal/application/use-cases"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
	"github.com/iwwwanow/garden/apps/server/internal/infrastructure/presentation/utils"
)

type DevHandler struct {
	tick        *usecases.DevTickUseCase
	users       *usecases.ListUsersUseCase
	giveSeeds   *usecases.GiveSeedsUseCase
	token       *usecases.DevTokenUseCase
	reset       *usecases.ResetDevDataUseCase
	coordinator *usecases.WorldCoordinator
}

func NewDevHandler(
	tick *usecases.DevTickUseCase,
	users *usecases.ListUsersUseCase,
	giveSeeds *usecases.GiveSeedsUseCase,
	token *usecases.DevTokenUseCase,
	reset *usecases.ResetDevDataUseCase,
	coordinator *usecases.WorldCoordinator,
) *DevHandler {
	return &DevHandler{tick: tick, users: users, giveSeeds: giveSeeds, token: token, reset: reset, coordinator: coordinator}
}

func (h *DevHandler) Tick(w http.ResponseWriter, r *http.Request) {
	if err := h.coordinator.Mutate(r.Context(), func(ctx context.Context) error {
		return h.tick.Execute(ctx)
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "tick failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *DevHandler) Users(w http.ResponseWriter, r *http.Request) {
	users, err := h.users.Execute(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load users")
		return
	}
	writeJSON(w, http.StatusOK, users)
}

func (h *DevHandler) Seeds(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FlowerID int `json:"flower_id"`
		Quantity int `json:"quantity"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.FlowerID == 0 {
		writeError(w, http.StatusBadRequest, "flower_id is required")
		return
	}
	if req.Quantity <= 0 {
		req.Quantity = 5
	}
	userID := utils.UserIDFromCtx(r.Context())
	if err := h.giveSeeds.Execute(r.Context(), userID, req.FlowerID, req.Quantity); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to give seeds")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user_id": userID, "flower_id": req.FlowerID, "added": req.Quantity})
}

func (h *DevHandler) Token(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID int `json:"user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserID == 0 {
		writeError(w, http.StatusBadRequest, "user_id is required")
		return
	}
	token, user, err := h.token.Execute(r.Context(), req.UserID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeError(w, http.StatusNotFound, "user not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to issue token")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"token": token, "user": user})
}

func (h *DevHandler) Reset(w http.ResponseWriter, r *http.Request) {
	if err := h.reset.Execute(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, "reset failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "note": "all user data cleared"})
}
