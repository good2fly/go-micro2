package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"ride-sharing/services/trip-service/internal/domain"

	"github.com/good2fly/go-micro/shared/httpjson"
)

type HandlerCfg struct {
	tripService domain.TripService
}

func New(service domain.TripService) *HandlerCfg {
	return &HandlerCfg{
		tripService: service,
	}
}

func (h *HandlerCfg) handlePreview(writer http.ResponseWriter, req *http.Request) {

	slog.Debug("handlePreview invoked")
	var previewReq previewTripRequest
	slog.Debug("handlePreview parsing request", "request", req)
	if err := json.NewDecoder(req.Body).Decode(&previewReq); err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
		return
	}
	defer req.Body.Close()

	route, err := h.tripService.GetRoute(req.Context(), previewReq.Pickup, previewReq.Destination)
	if err != nil {
		slog.Error("Failed to create trip preview", "error", err)
		http.Error(writer, "Failed to create preview", http.StatusInternalServerError)
		return
	}

	slog.Info("handlePreview: Preview route created", "route", route)

	httpjson.WriteJSON(writer, http.StatusOK, route)

	slog.Debug("handlePreview success")
}
