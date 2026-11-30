package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/rkofficial786/seatlock/internal/config"
)

func main() {

	cfg, err := config.Load()
	if err != nil {
		slog.Error("Load env", "err", err)
		os.Exit(1)
	}

	fmt.Println(cfg)

}
