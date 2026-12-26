package handlers

import (
	"context"
	"net/http"

	"github.com/iwwwanow/garden/apps/server/internal/application/use-cases"
)

type WorldHandler struct {
	reset       *usecases.ResetWorldUseCase
	coordinator *usecases.WorldCoordinator
}

func NewWorldHandler(reset *usecases.ResetWorldUseCase, coordinator *usecases.WorldCoordinator) *WorldHandler {
	return &WorldHandler{reset: reset, coordinator: coordinator}
}

// Reset godoc
// @Summary Reset the shared world
// @Description Resets the shared world and the test-user garden to the initial six-flower state. Accounts and tick runs are preserved.
// @Tags world
// @Produce json
// @Success 200 {object} WorldResetResponse "World reset"
// @Failure 500 {object} ErrorResponse "Failed to reset world"
// @Router /api/world/reset [post]
func (h *WorldHandler) Reset(w http.ResponseWriter, r *http.Request) {
	revision, err := h.coordinator.Reset(r.Context(), func(ctx context.Context) (int64, error) {
		return h.reset.Execute(ctx)
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "world reset failed")
		return
	}
	writeJSON(w, http.StatusOK, WorldResetResponse{Status: "ok", Revision: revision})
}
