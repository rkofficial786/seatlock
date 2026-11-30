package main

import (
	"log/slog"
	"os"

	"github.com/rkofficial786/seatlock/internal/config"
	"github.com/rkofficial786/seatlock/internal/logger"
)

func main() {

	cfg, err := config.Load()
	if err != nil {
		slog.Error("Load env", "err", err)
		os.Exit(1)
	}
	log := logger.New(cfg.Env, cfg.LogLevel)
	slog.SetDefault(log)

	slog.Info("Config loaded", "port", cfg.Port)

}
