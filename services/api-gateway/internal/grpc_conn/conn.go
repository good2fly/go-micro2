package grpc_conn

import (
	"os"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
)

func NewConnection() (*grpc.ClientConn, error) {
	tripServiceURL, ok := os.LookupEnv("TRIP_SERVICE_URL")
	if !ok {
		tripServiceURL = "trip-service:9093" // the K8 service name
	}

	return grpc.NewClient(tripServiceURL,
		grpc.WithTransportCredentials(insecure.NewCredentials()), // TODO: use TLS for prod

		// Keepalive: detect dead connections early
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                10 * time.Second, // ping every 10s if idle
			Timeout:             3 * time.Second,  // wait 3s for ping ack
			PermitWithoutStream: true,             // ping even with no active RPCs
		}),

		// Default service config with retries and load balancing
		grpc.WithDefaultServiceConfig(`{
			"loadBalancingConfig": [{"round_robin": {}}],
			"methodConfig": [{
				"name": [{"service": ""}],
				"retryPolicy": {
					"maxAttempts": 5,
					"initialBackoff": "1s",
					"maxBackoff": "100s",
					"backoffMultiplier": 2,
					"retryableStatusCodes": ["UNAVAILABLE", "UNKNOWN"]
				}
			}]
		}`),
	)
}
