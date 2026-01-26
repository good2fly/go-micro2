package domain

import (
	"context"
	"ride-sharing/shared/types"

	pb "ride-sharing/shared/generated/trip"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type RideFareModel struct {
	ID          primitive.ObjectID
	UserID      string
	PackageSlug string // e.g. van, luxury, sedan
	TotalPrice  float64
}

type TripModel struct {
	ID       primitive.ObjectID
	UserID   string // rider ID
	Status   string
	RideFare *RideFareModel
	Driver   *pb.TripDriver
}

type PricingConfig struct {
	BasePrice              float64
	PricePerUnitOfDistance float64
	PricePerMinutes        float64
}

type RideFarePricing struct {
	PackageSlug   string
	PricingConfig PricingConfig
}

type TripRepository interface {
	SaveTrip(ctx context.Context, trip *TripModel) (*TripModel, error)
	SaveRideFare(ctx context.Context, fare *RideFareModel) (*RideFareModel, error)
	GetRideFareByID(ctx context.Context, id string) (*RideFareModel, error)
	LoadPricingConfig(ctx context.Context) ([]RideFarePricing, error)
}

type TripService interface {
	CreateTrip(ctx context.Context, rideFareID string, userID string) (*TripModel, error)
	GetRoute(ctx context.Context, pickup, destination *types.Coordinate) (*types.OsrmApiResponse, error)
	GenerateTripFares(ctx context.Context, route *types.Route, userID string) ([]*RideFareModel, error)
}
