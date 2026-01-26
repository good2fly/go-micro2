package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"ride-sharing/services/api-gateway/internal/validation"
	"ride-sharing/shared/contracts"
	"ride-sharing/shared/generated/trip"

	"github.com/go-playground/validator/v10"
	"github.com/good2fly/go-micro/shared/httpjson"
)

func (c *apiConfig) handleTripPreview(writer http.ResponseWriter, req *http.Request) {

	slog.Debug("handleTripPreview: invoked")

	var reqBody previewTripRequest
	slog.Debug("handleTripPreview: parsing request", "request", req)
	if err := json.NewDecoder(req.Body).Decode(&reqBody); err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
		return
	}
	defer req.Body.Close()

	if !c.validateRequest(writer, reqBody) {
		return
	}

	// forward validated request to trip-service via gRPC

	slog.Debug("handleTripPreview: forwarding request to trip-service")
	resp, err := c.TripClient.Preview(req.Context(), &trip.PreviewRequest{
		UserID: reqBody.UserID,
		StartLocation: &trip.Coordinate{
			Latitude:  reqBody.Pickup.Latitude,
			Longitude: reqBody.Pickup.Longitude,
		},
		EndLocation: &trip.Coordinate{
			Latitude:  reqBody.Destination.Latitude,
			Longitude: reqBody.Destination.Longitude,
		},
	})
	if err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
		return
	}

	slog.Debug("handleTripPreview: Received response from trip-service", "response", resp)

	apiResp := contracts.APIResponse{Data: resp}
	httpjson.WriteJSON(writer, http.StatusOK, apiResp)

	slog.Debug("handleTripPreview: success")
}

func (c *apiConfig) handleTripStart(writer http.ResponseWriter, req *http.Request) {

	slog.Debug("handleTripStart: invoked")

	var reqBody startTripRequest
	slog.Debug("handleTripStart: parsing request", "request", req)
	if err := json.NewDecoder(req.Body).Decode(&reqBody); err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
		return
	}
	defer req.Body.Close()

	if !c.validateRequest(writer, reqBody) {
		return
	}

	// forward validated request to trip-service via gRPC

	slog.Debug("handleTripStart: forwarding request to trip-service")
	resp, err := c.TripClient.Create(req.Context(), &trip.CreateRequest{
		RideFareID: reqBody.RideFareID,
		UserID:     reqBody.UserID,
	})
	if err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
		return
	}

	slog.Debug("handleTripPreview: Received response from trip-service", "response", resp)

	apiResp := contracts.APIResponse{Data: resp}
	httpjson.WriteJSON(writer, http.StatusOK, apiResp)

	slog.Debug("handleTripStart: success")
}

func (c *apiConfig) validateRequest(writer http.ResponseWriter, request any) bool {
	slog.Debug("handleTripPreview: validating request", "request", request)
	err := validation.GetValidator().Struct(request)
	if err != nil {
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			for _, e := range validationErrors {
				slog.Error("Validation error", "Field", e.Field(), "tag", e.Tag(), "value", e.Value())
			}
		}
		http.Error(writer, "Failed to validate request", http.StatusBadRequest)
		return false
	}
	return true
}
