package main

import (
	"log/slog"
	"time"
)

func main() {

	slog.Info("Starting driver-serice")
	for {
		time.Sleep(3 * time.Second)
	}
}
