package repository

import (
	"context"
	"errors"
	"fmt"
	"ride-sharing/services/trip-service/internal/domain"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type inMemRepository struct {
	trips     map[string]*domain.TripModel
	rideFares map[string]*domain.RideFareModel
}

func NewInMemRepository() domain.TripRepository {
	return &inMemRepository{
		trips:     make(map[string]*domain.TripModel),
		rideFares: make(map[string]*domain.RideFareModel),
	}
}

func (repo *inMemRepository) SaveTrip(ctx context.Context, trip *domain.TripModel) (*domain.TripModel, error) {
	if trip.ID == primitive.NilObjectID {
		return nil, errors.New("Trip must have non-zero ID to be saved")
	}
	repo.trips[trip.ID.Hex()] = trip
	return trip, nil
}

func (repo *inMemRepository) SaveRideFare(ctx context.Context, fare *domain.RideFareModel) (*domain.RideFareModel, error) {
	if fare.ID == primitive.NilObjectID {
		return nil, errors.New("Fare must have non-zero ID to be saved")
	}
	repo.rideFares[fare.ID.Hex()] = fare
	return fare, nil
}

// GetRideFareByID implements [domain.TripRepository].
func (repo *inMemRepository) GetRideFareByID(ctx context.Context, id string) (*domain.RideFareModel, error) {
	rideFare, ok := repo.rideFares[id]
	if !ok {
		return nil, fmt.Errorf("Unable to load ride fare by ID=%s", id)
	}
	return rideFare, nil
}

func (repo *inMemRepository) LoadPricingConfig(ctx context.Context) ([]domain.RideFarePricing, error) {
	return []domain.RideFarePricing{
		{
			PackageSlug: "sedan",
			PricingConfig: domain.PricingConfig{
				BasePrice:              5.0,
				PricePerUnitOfDistance: 0.01,
				PricePerMinutes:        0.0025,
			},
		},
		{
			PackageSlug: "suv",
			PricingConfig: domain.PricingConfig{
				BasePrice:              10.0,
				PricePerUnitOfDistance: 0.015,
				PricePerMinutes:        0.0025,
			},
		},
		{
			PackageSlug: "van",
			PricingConfig: domain.PricingConfig{
				BasePrice:              15.0,
				PricePerUnitOfDistance: 0.02,
				PricePerMinutes:        0.0033,
			},
		},
		{
			PackageSlug: "luxury",
			PricingConfig: domain.PricingConfig{
				BasePrice:              20.0,
				PricePerUnitOfDistance: 0.05,
				PricePerMinutes:        0.003,
			},
		},
	}, nil
}
