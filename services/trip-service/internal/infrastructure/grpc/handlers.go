package grpc

import (
	"context"
	"log/slog"
	"ride-sharing/services/trip-service/internal/domain"
	pb "ride-sharing/shared/generated/trip"
	"ride-sharing/shared/types"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type gRPCHandler struct {
	pb.UnimplementedTripServiceServer
	service domain.TripService
}

func NewGRPCHandler(server *grpc.Server, service domain.TripService) *gRPCHandler {

	handler := &gRPCHandler{
		service: service,
	}
	pb.RegisterTripServiceServer(server, handler)
	return handler
}

func (h *gRPCHandler) Preview(ctx context.Context, req *pb.PreviewRequest) (*pb.PreviewResponse, error) {
	pickup := fromProtoCoord(req.StartLocation)
	destination := fromProtoCoord(req.EndLocation)

	osrmApiResponse, err := h.service.GetRoute(ctx, &pickup, &destination)
	if err != nil {
		slog.Error("Failed to create trip preview", "error", err)
		return nil, status.Errorf(codes.Internal, "Failed to get route: %v", err)
	}

	slog.Info("Preview: Route created", "route", osrmApiResponse)

	route := &types.Route{
		Distance: osrmApiResponse.Routes[0].Distance,
		Duration: osrmApiResponse.Routes[0].Duration,
		Geometry: []*types.Geometry{}, // TODO we don't need the geometry for now but perhaps later
	}

	estimatedFares, err := h.service.GenerateTripFares(ctx, route, req.UserID)
	if err != nil {
		slog.Error("Failed to estimate trip fares", "error", err)
		return nil, status.Errorf(codes.Internal, "Failed to get route: %v", err)
	}

	return &pb.PreviewResponse{
		TripID:    "trip1",
		Route:     toProtoRoute(osrmApiResponse),
		RideFares: toProtoRideFares(estimatedFares),
	}, nil
}

func (h *gRPCHandler) Create(ctx context.Context, req *pb.CreateRequest) (*pb.CreateResponse, error) {

	trip, err := h.service.CreateTrip(ctx, req.RideFareID, req.UserID)
	if err != nil {
		return nil, err
	}

	return &pb.CreateResponse{
		TripID: trip.ID.Hex(),
		// TODO what about thr Trip field?
	}, nil

	// TODO publish event
}

func toProtoRideFare(rideFare *domain.RideFareModel) *pb.RideFare {
	return &pb.RideFare{
		Id:                rideFare.ID.Hex(),
		UserID:            rideFare.UserID,
		PackageSlug:       rideFare.PackageSlug,
		TotalPriceInCents: rideFare.TotalPrice * 100.0,
	}
}

func toProtoRideFares(rideFares []*domain.RideFareModel) []*pb.RideFare {

	results := make([]*pb.RideFare, len(rideFares))
	for i, f := range rideFares {
		results[i] = toProtoRideFare(f)
	}
	return results
}

// message PreviewResponse {
//   string trip_id = 1;
//   Route route = 2;
//   repeated RideFare ride_fare = 3;
// }

// message Route {
//   repeated Geometry geometry = 1;
//   double distance = 2;
//   double duration = 3;
// }

// message Geometry {
//   repeated Coordinate coordinates = 1;
// }

//	message RideFare {
//	  string id = 1;
//	  string user_id = 2;
//	  string vehicle_type = 3;
//	  double total_price = 4;
//	}
func toProtoCoord(coord []float64) *pb.Coordinate {
	return &pb.Coordinate{
		Latitude:  coord[0],
		Longitude: coord[1],
	}
}

func fromProtoCoord(coord *pb.Coordinate) types.Coordinate {
	return types.Coordinate{
		Latitude:  coord.Latitude,
		Longitude: coord.Longitude,
	}
}

func toProtoRoute(o *types.OsrmApiResponse) *pb.Route {
	osrmRoute := o.Routes[0]
	geometry := osrmRoute.Geometry.Coordinates
	protoCoords := make([]*pb.Coordinate, len(geometry))
	for i, coord := range geometry {
		protoCoords[i] = toProtoCoord(coord)
	}

	return &pb.Route{
		Geometry: []*pb.Geometry{{
			Coordinates: protoCoords,
		}},
		Distance: osrmRoute.Distance,
		Duration: osrmRoute.Duration,
	}
}
