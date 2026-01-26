package api

import (
	"net/http"
)

func (c *apiConfig) Routes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /trip/preview", c.enableCORS(c.handleTripPreview))
	mux.HandleFunc("POST /trip/start", c.enableCORS(c.handleTripStart))
	mux.HandleFunc("/ws/drivers", handleDriversWebSocket)
	mux.HandleFunc("/ws/riders", handleRidersWebSocket)
	return mux
}
