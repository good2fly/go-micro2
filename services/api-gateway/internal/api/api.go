package api

import (
	"ride-sharing/shared/generated/trip"

	"google.golang.org/grpc"
)

type apiConfig struct {
	TripClient trip.TripServiceClient
}

func NewApiConfig(conn *grpc.ClientConn) *apiConfig {

	return &apiConfig{
		TripClient: trip.NewTripServiceClient(conn),
	}
}
