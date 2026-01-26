package api

import (
	"fmt"
	"log/slog"
	"net/http"
	"ride-sharing/shared/contracts"
	"ride-sharing/shared/util"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(req *http.Request) bool {
		return true
	},
}

func handleRidersWebSocket(writer http.ResponseWriter, req *http.Request) {

	slog.Debug("handleRidersWebSocket: invoked")

	userID := req.URL.Query().Get("userID")
	if userID == "" {
		errMsg := "No user ID provided"
		slog.Error(errMsg)
		http.Error(writer, errMsg, http.StatusBadRequest)
	}

	conn, err := upgrader.Upgrade(writer, req, nil)
	if err != nil {
		errMsg := fmt.Sprintf("Websocket upgrade failed: %v", err)
		slog.Error(errMsg)
		http.Error(writer, errMsg, http.StatusInternalServerError)
	}
	defer conn.Close()

	for {
		msgType, msg, err := conn.ReadMessage()
		if err != nil {
			slog.Error("Error reading message: %v", err)
			break
		}
		slog.Debug("handleRidersWebSocket: Message received", "type", msgType, "message", msg)
	}

}

type Driver struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	ProfilePicture string `json:"profilePicture"`
	LicensePlate   string `json:"licensePlate"`
	PackageSlug    string `json:"packageSlug"`
}

func handleDriversWebSocket(writer http.ResponseWriter, req *http.Request) {

	slog.Debug("handleRidersWebSocket: invoked")

	userID := req.URL.Query().Get("userID")
	if userID == "" {
		errMsg := "No user ID provided"
		slog.Error(errMsg)
		http.Error(writer, errMsg, http.StatusBadRequest)
	}

	packageSlug := req.URL.Query().Get("packageSlug")
	if packageSlug == "" {
		errMsg := "No package slug provided"
		slog.Error(errMsg)
		http.Error(writer, errMsg, http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(writer, req, nil)
	if err != nil {
		errMsg := fmt.Sprintf("Websocket upgrade failed: %v", err)
		slog.Error(errMsg)
		http.Error(writer, errMsg, http.StatusInternalServerError)
		return
	}
	defer conn.Close()

	msg := contracts.WSMessage{
		Type: contracts.DriverCmdRegister,
		Data: Driver{
			ID:             userID,
			Name:           "Foo Bar",
			ProfilePicture: util.GetRandomAvatar(1),
			LicensePlate:   "HU1234",
			PackageSlug:    packageSlug,
		},
	}
	if err = conn.WriteJSON(msg); err != nil {
		errMsg := fmt.Sprintf("Failed to send driver registration message: %v", err)
		slog.Error(errMsg)
		http.Error(writer, errMsg, http.StatusInternalServerError)
		return
	}

	for {
		msgType, msg, err := conn.ReadMessage()
		if err != nil {
			slog.Error("Error reading message: %v", err)
			break
		}
		slog.Debug("handleDriversWebSocket: Message received", "type", msgType, "message", msg)
	}

}
