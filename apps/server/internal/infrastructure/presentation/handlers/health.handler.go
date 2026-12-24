package handlers

import "net/http"

// Health godoc
// @Summary Health check
// @Tags health
// @Produce json
// @Success 200 {object} StatusResponse "Service is healthy"
// @Router /health [get]
// @Router /healthz [get]
func Health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
