package logger

import (
	"log/slog"
	"os"
)

var inited = false

func init() {
	if !inited {
		// One-time setup: Text mode + Show Source + Level control
		opts := &slog.HandlerOptions{

			Level: slog.LevelDebug, // Or set this based on an os.Getenv
		}

		logger := slog.New(slog.NewTextHandler(os.Stdout, opts))
		slog.SetDefault(logger)
	}
	inited = true
}
