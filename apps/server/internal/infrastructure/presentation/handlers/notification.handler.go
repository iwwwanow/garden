package handlers

import (
	"net/http"

	"github.com/iwwwanow/garden/apps/server/internal/application/use-cases"
	"github.com/iwwwanow/garden/apps/server/internal/infrastructure/presentation/utils"
)

type NotificationHandler struct {
	list     *usecases.ListNotificationsUseCase
	markRead *usecases.MarkNotificationsReadUseCase
}

func NewNotificationHandler(list *usecases.ListNotificationsUseCase, markRead *usecases.MarkNotificationsReadUseCase) *NotificationHandler {
	return &NotificationHandler{list: list, markRead: markRead}
}

// List godoc
// @Summary List the current user's notifications
// @Tags notifications
// @Produce json
// @Security BearerAuth
// @Success 200 {array} NotificationResponse "Notifications"
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 500 {object} ErrorResponse "Failed to load notifications"
// @Router /api/notifications [get]
func (h *NotificationHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := utils.UserIDFromCtx(r.Context())
	list, err := h.list.Execute(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load notifications")
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// MarkRead godoc
// @Summary Mark all notifications as read
// @Tags notifications
// @Produce json
// @Security BearerAuth
// @Success 200 {object} StatusResponse "Notifications marked as read"
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 500 {object} ErrorResponse "Failed to mark notifications"
// @Router /api/notifications/read [patch]
func (h *NotificationHandler) MarkRead(w http.ResponseWriter, r *http.Request) {
	userID := utils.UserIDFromCtx(r.Context())
	if err := h.markRead.Execute(r.Context(), userID); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to mark notifications")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
