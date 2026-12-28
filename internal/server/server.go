// Package server listens on the configured address and serves a handler
// until it's told to stop.
package server

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"
)

// Listen opens the address the server serves on. A failure names the variable
// that sets it.
func Listen(addr string) (net.Listener, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("listen on ADDR (or --addr) %q: %w", addr, err)
	}
	return ln, nil
}

// Serve answers requests on ln until ctx ends, then waits up to drain for the
// ones in flight. It returns an error when they outlast it.
func Serve(ctx context.Context, ln net.Listener, handler http.Handler, drain time.Duration) error {
	srv := &http.Server{
		Handler: handler,
		// Keep this below drain. Shutdown leaves a connection with no request
		// on it alone for about 5 seconds, so only this timeout closes it in
		// time for a clean stop.
		ReadHeaderTimeout: 3 * time.Second,
	}

	// srv.Serve returns as soon as Shutdown starts, so its result can't end
	// this function once ctx has ended.
	failed := make(chan error, 1)
	go func() { failed <- srv.Serve(ln) }()

	select {
	case err := <-failed:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), drain)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: requests still in flight after %s: %w", drain, err)
	}
	return nil
}
