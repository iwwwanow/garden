package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/iwwwanow/garden/apps/server/internal/application/use-cases"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type LeaderboardHandler struct {
	leaderboard *usecases.LeaderboardUseCase
}

func NewLeaderboardHandler(leaderboard *usecases.LeaderboardUseCase) *LeaderboardHandler {
	return &LeaderboardHandler{leaderboard: leaderboard}
}

// Leaderboard godoc
// @Summary Get the leaderboard
// @Tags leaderboard
// @Produce json
// @Security BearerAuth
// @Param tab query string false "Leaderboard tab (default fd)" Enums(fd, streak, seeds)
// @Param limit query int false "Maximum entries (1-100, default 100)"
// @Param offset query int false "Offset (default 0)"
// @Success 200 {array} LeaderboardEntryResponse "Leaderboard entries"
// @Failure 400 {object} ErrorResponse "Invalid tab"
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 500 {object} ErrorResponse "Failed to load leaderboard"
// @Router /api/leaderboard [get]
func (h *LeaderboardHandler) Leaderboard(w http.ResponseWriter, r *http.Request) {
	limit := 100
	offset := 0
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			offset = n
		}
	}
	tab := r.URL.Query().Get("tab")
	entries, err := h.leaderboard.Execute(r.Context(), tab, limit, offset)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidTab) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to load leaderboard")
		return
	}
	writeJSON(w, http.StatusOK, entries)
}
