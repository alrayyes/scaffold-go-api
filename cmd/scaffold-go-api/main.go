// Command scaffold-go-api is the composition root for the scaffold's example
// service: it wires the in-memory widget store to the handlers and hands
// the server to the command line. A project stamped from this template replaces
// the store with a real one and grows internal/api from there — see CLAUDE.md.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	scaffoldgoapi "github.com/alrayyes/scaffold-go-api/internal/api"
	"github.com/alrayyes/scaffold-go-api/internal/cli"
	"github.com/alrayyes/scaffold-go-api/internal/config"
	"github.com/alrayyes/scaffold-go-api/internal/server"
)

// version is stamped in at build time by goreleaser, from the tag. "dev" is
// what a plain `go build` reports, which is the honest answer for a binary
// built off an unknown tree.
var version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := cli.New(version, serve).ExecuteContext(ctx); err != nil {
		slog.Error("command failed", "error", err)
		stop()
		os.Exit(1)
	}
}

func serve(ctx context.Context, cfg config.Config) error {
	widgets := map[string]scaffoldgoapi.Widget{
		"hammer": {ID: "hammer", Name: "Claw hammer"},
	}

	ln, err := server.Listen(cfg.Addr)
	if err != nil {
		return err
	}
	slog.Info("starting", "version", version, "addr", cfg.Addr)
	return server.Serve(ctx, ln, scaffoldgoapi.NewMux(widgets), 5*time.Second)
}
