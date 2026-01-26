package api

import (
	"log/slog"
	"net/http"
)

func (h *HandlerCfg) Routes() *http.ServeMux {

	slog.Debug("Creating routes")
	mux := http.NewServeMux()

	mux.HandleFunc("POST /preview", h.handlePreview)

	return mux
}
