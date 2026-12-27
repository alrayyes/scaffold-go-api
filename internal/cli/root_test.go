package cli_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/alrayyes/scaffold-go-api/internal/cli"
	"github.com/alrayyes/scaffold-go-api/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// run executes the command line and reports what the server was started with,
// nil when it never was.
func run(t *testing.T, args ...string) (started *config.Config, out string, err error) {
	t.Helper()
	cmd := cli.New("v1.2.3", func(_ context.Context, cfg config.Config) error {
		started = &cfg
		return nil
	})
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetArgs(args)
	err = cmd.ExecuteContext(context.Background())
	return started, buf.String(), err
}

// No t.Parallel: t.Setenv forbids it.
func TestCommandLine(t *testing.T) {
	t.Run("help lists the commands", func(t *testing.T) {
		_, out, err := run(t, "--help")

		require.NoError(t, err)
		for _, name := range []string{"serve", "help", "completion"} {
			assert.Regexp(t, `(?m)^  `+name+` `, out)
		}
	})

	t.Run("version prints the stamped version", func(t *testing.T) {
		_, out, err := run(t, "--version")

		require.NoError(t, err)
		assert.Contains(t, out, "v1.2.3")
	})

	for name, args := range map[string][]string{"no command serves": {}, "serve serves": {"serve"}} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("ADDR", "")
			started, _, err := run(t, args...)

			require.NoError(t, err)
			require.NotNil(t, started)
			assert.Equal(t, ":8080", started.Addr)
		})
	}

	t.Run("ADDR sets the address", func(t *testing.T) {
		t.Setenv("ADDR", "127.0.0.1:9000")
		started, _, err := run(t)

		require.NoError(t, err)
		require.NotNil(t, started)
		assert.Equal(t, "127.0.0.1:9000", started.Addr)
	})

	t.Run("the flag wins over ADDR", func(t *testing.T) {
		t.Setenv("ADDR", ":9000")
		started, _, err := run(t, "serve", "--addr", ":9001")

		require.NoError(t, err)
		require.NotNil(t, started)
		assert.Equal(t, ":9001", started.Addr)
	})

	t.Run("an invalid ADDR is named and nothing starts", func(t *testing.T) {
		t.Setenv("ADDR", "8080")
		started, _, err := run(t)

		require.ErrorContains(t, err, "ADDR")
		assert.Nil(t, started)
	})

	t.Run("the caller's context reaches the server", func(t *testing.T) {
		t.Setenv("ADDR", "")
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		var got error
		cmd := cli.New("dev", func(ctx context.Context, _ config.Config) error {
			got = ctx.Err()
			return nil
		})
		cmd.SetArgs([]string{})

		require.NoError(t, cmd.ExecuteContext(ctx))
		assert.ErrorIs(t, got, context.Canceled)
	})

	t.Run("an unknown command fails and nothing starts", func(t *testing.T) {
		started, _, err := run(t, "sevre")

		require.Error(t, err)
		assert.Nil(t, started)
	})
}
