package api

import "ride-sharing/shared/types"

type previewTripRequest struct {
	UserID      string            `json:"userID" validate:"required"`
	Pickup      *types.Coordinate `json:"pickup" validate:"required"`
	Destination *types.Coordinate `json:"destination" validate:"required"`
}
