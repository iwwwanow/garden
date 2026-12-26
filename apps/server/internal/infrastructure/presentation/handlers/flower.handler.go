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

type FlowerHandler struct {
	list         *usecases.ListFlowersUseCase
	get          *usecases.GetFlowerUseCase
	userFlowers  *usecases.GetUserFlowersUseCase
	water        *usecases.WaterUseCase
	plant        *usecases.PlantUseCase
	requestWater *usecases.RequestWateringUseCase
	coordinator  *usecases.WorldCoordinator
}

func NewFlowerHandler(
	list *usecases.ListFlowersUseCase,
	get *usecases.GetFlowerUseCase,
	userFlowers *usecases.GetUserFlowersUseCase,
	water *usecases.WaterUseCase,
	plant *usecases.PlantUseCase,
	requestWater *usecases.RequestWateringUseCase,
	coordinator *usecases.WorldCoordinator,
) *FlowerHandler {
	return &FlowerHandler{list: list, get: get, userFlowers: userFlowers, water: water, plant: plant, requestWater: requestWater, coordinator: coordinator}
}

// List godoc
// @Summary List flower templates
// @Tags flowers
// @Produce json
// @Security BearerAuth
// @Success 200 {array} FlowerResponse "Season flower templates"
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 500 {object} ErrorResponse "Failed to load flowers"
// @Router /api/flowers [get]
func (h *FlowerHandler) List(w http.ResponseWriter, r *http.Request) {
	flowers, err := h.list.Execute(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load flowers")
		return
	}
	writeJSON(w, http.StatusOK, flowers)
}

// GetByID godoc
// @Summary Get a flower template by ID
// @Tags flowers
// @Produce json
// @Security BearerAuth
// @Param id path int true "Flower template ID"
// @Success 200 {object} FlowerResponse "Flower template"
// @Failure 400 {object} ErrorResponse "Invalid flower id"
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 404 {object} ErrorResponse "Flower not found"
// @Failure 500 {object} ErrorResponse "Failed to load flower"
// @Router /api/flowers/{id} [get]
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

// GetUserFlowers godoc
// @Summary List a user's flowers
// @Tags flowers
// @Produce json
// @Security BearerAuth
// @Param userId path int true "Owner user ID"
// @Success 200 {array} UserFlowerResponse "User's flowers (hidden dried flowers omitted for non-owners)"
// @Failure 400 {object} ErrorResponse "Invalid user id"
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 500 {object} ErrorResponse "Failed to load flowers"
// @Router /api/flowers/user/{userId} [get]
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

// Water godoc
// @Summary Water a flower
// @Tags flowers
// @Produce json
// @Security BearerAuth
// @Param id path int true "User flower ID"
// @Success 200 {object} StatusResponse "Flower watered"
// @Failure 400 {object} ErrorResponse "Invalid flower id"
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 404 {object} ErrorResponse "Flower not found"
// @Failure 409 {object} ErrorResponse "Flower already watered today"
// @Failure 422 {object} ErrorResponse "Flower is dried"
// @Failure 500 {object} ErrorResponse "Watering failed"
// @Router /api/flowers/{id}/water [post]
func (h *FlowerHandler) Water(w http.ResponseWriter, r *http.Request) {
	userFlowerID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid flower id")
		return
	}
	callerID := utils.UserIDFromCtx(r.Context())
	err = h.coordinator.Mutate(r.Context(), func(ctx context.Context) error {
		return h.water.Execute(ctx, userFlowerID, callerID)
	})
	if err != nil {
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

// RequestWatering godoc
// @Summary Ask other players to water a flower
// @Tags flowers
// @Produce json
// @Security BearerAuth
// @Param id path int true "User flower ID"
// @Success 200 {object} StatusResponse "Watering requested"
// @Failure 400 {object} ErrorResponse "Invalid flower id"
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 404 {object} ErrorResponse "Flower not found"
// @Failure 409 {object} ErrorResponse "Watering already requested today"
// @Failure 422 {object} ErrorResponse "Flower is dried"
// @Failure 500 {object} ErrorResponse "Request failed"
// @Router /api/flowers/{id}/request-watering [post]
func (h *FlowerHandler) RequestWatering(w http.ResponseWriter, r *http.Request) {
	userFlowerID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid flower id")
		return
	}
	callerID := utils.UserIDFromCtx(r.Context())
	err = h.coordinator.Exclusive(r.Context(), func(ctx context.Context) error {
		return h.requestWater.Execute(ctx, userFlowerID, callerID)
	})
	if err != nil {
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

// Plant godoc
// @Summary Plant a flower from a seed
// @Tags flowers
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body PlantFlowerRequest true "Flower template to plant"
// @Success 201 {object} UserFlowerResponse "Planted flower"
// @Failure 400 {object} ErrorResponse "Invalid request body"
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 404 {object} ErrorResponse "Flower template not found"
// @Failure 422 {object} ErrorResponse "Cannot plant (no seed, limit reached, or already planted today)"
// @Failure 500 {object} ErrorResponse "Planting failed"
// @Router /api/flowers/plant [post]
func (h *FlowerHandler) Plant(w http.ResponseWriter, r *http.Request) {
	var req PlantFlowerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.FlowerID == 0 {
		writeError(w, http.StatusBadRequest, "flower_id is required")
		return
	}
	userID := utils.UserIDFromCtx(r.Context())
	var uf *domain.UserFlower
	err := h.coordinator.Mutate(r.Context(), func(ctx context.Context) error {
		var err error
		uf, err = h.plant.Execute(ctx, userID, req.FlowerID)
		return err
	})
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
