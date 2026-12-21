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

type FlowerHandler struct {
	list         *usecases.ListFlowersUseCase
	get          *usecases.GetFlowerUseCase
	userFlowers  *usecases.GetUserFlowersUseCase
	water        *usecases.WaterUseCase
	plant        *usecases.PlantUseCase
	requestWater *usecases.RequestWateringUseCase
}

func NewFlowerHandler(
	list *usecases.ListFlowersUseCase,
	get *usecases.GetFlowerUseCase,
	userFlowers *usecases.GetUserFlowersUseCase,
	water *usecases.WaterUseCase,
	plant *usecases.PlantUseCase,
	requestWater *usecases.RequestWateringUseCase,
) *FlowerHandler {
	return &FlowerHandler{list: list, get: get, userFlowers: userFlowers, water: water, plant: plant, requestWater: requestWater}
}

func (h *FlowerHandler) List(w http.ResponseWriter, r *http.Request) {
	flowers, err := h.list.Execute(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load flowers")
		return
	}
	writeJSON(w, http.StatusOK, flowers)
}

func (h *FlowerHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid flower id")
		return
	}
	flower, err := h.get.Execute(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeError(w, http.StatusNotFound, "flower not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to load flower")
		return
	}
	writeJSON(w, http.StatusOK, flower)
}

func (h *FlowerHandler) GetUserFlowers(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.Atoi(chi.URLParam(r, "userId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	viewerID := utils.UserIDFromCtx(r.Context())
	flowers, err := h.userFlowers.Execute(r.Context(), userID, viewerID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load flowers")
		return
	}
	writeJSON(w, http.StatusOK, flowers)
}

func (h *FlowerHandler) Water(w http.ResponseWriter, r *http.Request) {
	userFlowerID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid flower id")
		return
	}
	callerID := utils.UserIDFromCtx(r.Context())
	if err := h.water.Execute(r.Context(), userFlowerID, callerID); err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, domain.ErrFlowerDried):
			writeError(w, http.StatusUnprocessableEntity, err.Error())
		case errors.Is(err, domain.ErrAlreadyWatered):
			writeError(w, http.StatusConflict, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "watering failed")
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *FlowerHandler) RequestWatering(w http.ResponseWriter, r *http.Request) {
	userFlowerID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid flower id")
		return
	}
	callerID := utils.UserIDFromCtx(r.Context())
	if err := h.requestWater.Execute(r.Context(), userFlowerID, callerID); err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			writeError(w, http.StatusNotFound, "flower not found")
		case errors.Is(err, domain.ErrFlowerDried):
			writeError(w, http.StatusUnprocessableEntity, err.Error())
		case errors.Is(err, domain.ErrAlreadyRequested):
			writeError(w, http.StatusConflict, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "request failed")
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *FlowerHandler) Plant(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FlowerID int `json:"flower_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.FlowerID == 0 {
		writeError(w, http.StatusBadRequest, "flower_id is required")
		return
	}
	userID := utils.UserIDFromCtx(r.Context())
	uf, err := h.plant.Execute(r.Context(), userID, req.FlowerID)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			writeError(w, http.StatusNotFound, "flower template not found")
		case errors.Is(err, domain.ErrMaxFlowers), errors.Is(err, domain.ErrInsufficientSeeds), errors.Is(err, domain.ErrPlantLimitReached):
			writeError(w, http.StatusUnprocessableEntity, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "planting failed")
		}
		return
	}
	writeJSON(w, http.StatusCreated, uf)
}
