// Command scaffold-go-api is the composition root for the scaffold's example
// service: it wires the in-memory widget store to the handlers and hands
// the server to the command line. A project stamped from this template replaces the store with
// a real one and grows internal/api from there — see CLAUDE.md.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	scaffoldgoapi "github.com/alrayyes/scaffold-go-api/internal/api"
	"github.com/alrayyes/scaffold-go-api/internal/cli"
	"github.com/alrayyes/scaffold-go-api/internal/config"
)

// version is stamped in at build time by goreleaser, from the tag. "dev" is
// what a plain `go build` reports, which is the honest answer for a binary
// built off an unknown tree.
var version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := cli.New(version, serve).ExecuteContext(ctx); err != nil {
		slog.Error("server stopped", "error", err)
		stop()
		os.Exit(1)
	}
}

func serve(ctx context.Context, cfg config.Config) error {
	widgets := map[string]scaffoldgoapi.Widget{
		"hammer": {ID: "hammer", Name: "Claw hammer"},
	}

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           scaffoldgoapi.NewMux(widgets),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			slog.Error("shutdown", "error", err)
		}
	}()

	slog.Info("starting", "version", version, "addr", cfg.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
