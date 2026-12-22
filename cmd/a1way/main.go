package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"

	"github.com/su1uv/a1way/internal/config"
)

func main() {
	fmt.Println("Hello, World!")
}

func run(ctx context.Context, getenv func(string) string, stdout io.Writer) error {
	cfg, err := config.LoadConfig(getenv)
	if err != nil {
		return err
	}

	logger = slog.New(slog.NewJSONHandler(stdout, nil))

	return nil
}
