package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/iwwwanow/garden/apps/server/internal/application/use-cases"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
	"github.com/iwwwanow/garden/apps/server/internal/infrastructure/presentation/utils"
)

type SeedHandler struct {
	list    *usecases.ListSeedsUseCase
	share   *usecases.ShareSeedsUseCase
	request *usecases.RequestSeedsUseCase
}

func NewSeedHandler(list *usecases.ListSeedsUseCase, share *usecases.ShareSeedsUseCase, request *usecases.RequestSeedsUseCase) *SeedHandler {
	return &SeedHandler{list: list, share: share, request: request}
}

func (h *SeedHandler) GetSeeds(w http.ResponseWriter, r *http.Request) {
	userID := utils.UserIDFromCtx(r.Context())
	seeds, err := h.list.Execute(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load seeds")
		return
	}
	writeJSON(w, http.StatusOK, seeds)
}

func (h *SeedHandler) Share(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ToUserID int `json:"to_user_id"`
		FlowerID int `json:"flower_id"`
		Quantity int `json:"quantity"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.ToUserID == 0 || req.FlowerID == 0 || req.Quantity <= 0 {
		writeError(w, http.StatusBadRequest, "to_user_id, flower_id and quantity are required")
		return
	}
	fromUserID := utils.UserIDFromCtx(r.Context())
	if err := h.share.Execute(r.Context(), fromUserID, req.ToUserID, req.FlowerID, req.Quantity); err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			writeError(w, http.StatusNotFound, "recipient not found")
		case errors.Is(err, domain.ErrInsufficientSeeds), errors.Is(err, domain.ErrInvalidQuantity):
			writeError(w, http.StatusUnprocessableEntity, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "share failed")
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *SeedHandler) Request(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		FlowerID int    `json:"flower_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Username == "" || req.FlowerID == 0 {
		writeError(w, http.StatusBadRequest, "username and flower_id are required")
		return
	}
	requesterID := utils.UserIDFromCtx(r.Context())
	if err := h.request.Execute(r.Context(), requesterID, req.Username, req.FlowerID); err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			writeError(w, http.StatusNotFound, "user or flower not found")
		case errors.Is(err, domain.ErrCannotRequestFromSelf):
			writeError(w, http.StatusUnprocessableEntity, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "request failed")
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
