package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"ride-sharing/services/trip-service/internal/domain"
	"ride-sharing/shared/types"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type tripServiceImpl struct {
	repository domain.TripRepository
}

func NewService(repo domain.TripRepository) domain.TripService {
	return &tripServiceImpl{repo}
}

func (svc *tripServiceImpl) CreateTrip(ctx context.Context, rideFareID string, userID string) (*domain.TripModel, error) {

	rideFare, err := svc.repository.GetRideFareByID(ctx, rideFareID)
	if err != nil {
		return nil, err
	}

	if rideFare == nil {
		return nil, fmt.Errorf("Ride fare by ID=%s does not exist", rideFareID)
	}

	if rideFare.UserID != userID {
		return nil, fmt.Errorf("Ride fare does not belong to user %s", userID)
	}

	trip := &domain.TripModel{
		ID:       primitive.NewObjectID(),
		UserID:   userID,
		Status:   "pending",
		RideFare: rideFare,
	}
	return svc.repository.SaveTrip(ctx, trip)
}

func (svc *tripServiceImpl) GetRoute(ctx context.Context, pickup, destination *types.Coordinate) (*types.OsrmApiResponse, error) {
	url := fmt.Sprintf(
		"http://router.project-osrm.org/route/v1/driving/%f,%f;%f,%f?overview=full&geometries=geojson",
		pickup.Longitude, pickup.Latitude,
		destination.Longitude, destination.Latitude,
	)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("Failed to fetch route from OSRM: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("Failed to read the response: %w", err)
	}
	var routeResp types.OsrmApiResponse
	if err = json.Unmarshal(body, &routeResp); err != nil {
		return nil, fmt.Errorf("Failed to read unmarshal the OSRM response: %w", err)
	}

	return &routeResp, nil
}

func (svc *tripServiceImpl) GenerateTripFares(ctx context.Context, route *types.Route, userID string) ([]*domain.RideFareModel, error) {

	slog.Info("Generating trip fares", "userID", userID)
	pricingList, err := svc.repository.LoadPricingConfig(ctx)
	if err != nil {
		return nil, err
	}

	results := make([]*domain.RideFareModel, len(pricingList))
	for i, pricing := range pricingList {
		fare := &domain.RideFareModel{
			ID:          primitive.NewObjectID(),
			UserID:      userID,
			PackageSlug: pricing.PackageSlug,
			TotalPrice:  svc.estimatePrice(pricing.PricingConfig, route),
		}
		if _, err := svc.repository.SaveRideFare(ctx, fare); err != nil {
			return nil, fmt.Errorf("failed to save trip fare: %w", err)
		}
		results[i] = fare
	}
	slog.Debug("Generated price estimates", "ride fares", results)
	return results, nil
}

func (svc *tripServiceImpl) estimatePrice(pricingConfig domain.PricingConfig, route *types.Route) float64 {

	distanceFare := route.Distance * pricingConfig.PricePerUnitOfDistance
	timeFare := route.Duration * pricingConfig.PricePerMinutes
	totalPrice := pricingConfig.BasePrice + distanceFare + timeFare
	slog.Debug("Calculating fare price", "config", pricingConfig, "Distance", route.Distance, "duration", route.Duration, "total", totalPrice)
	return totalPrice
}
