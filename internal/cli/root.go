// Package cli is the command line: it reads the settings and hands them to
// the server.
package cli

import (
	"context"

	"github.com/alrayyes/scaffold-go-api/internal/config"
	"github.com/spf13/cobra"
)

// Serve runs the server until ctx ends.
type Serve func(ctx context.Context, cfg config.Config) error

// New builds the root command. Running it with no command serves, as the
// Docker image does. The caller reports the error Execute returns.
func New(version string, serve Serve) *cobra.Command {
	run := func(cmd *cobra.Command, _ []string) error {
		cfg, err := config.Load(cmd.Flags())
		if err != nil {
			return err
		}
		return serve(cmd.Context(), cfg)
	}

	root := &cobra.Command{
		Use:           "scaffold-go-api",
		Short:         "The scaffold's example API",
		Version:       version,
		Args:          cobra.NoArgs,
		RunE:          run,
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.PersistentFlags().String("addr", config.DefaultAddr, "address to listen on (env ADDR)")
	root.AddCommand(&cobra.Command{
		Use:   "serve",
		Short: "Serve the API (the default)",
		Args:  cobra.NoArgs,
		RunE:  run,
	})
	return root
}
