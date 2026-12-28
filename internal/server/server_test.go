package server_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/alrayyes/scaffold-go-api/internal/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestServe(t *testing.T) {
	t.Parallel()

	ln, err := server.Listen("127.0.0.1:0")
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- server.Serve(ctx, ln, http.NotFoundHandler(), time.Second)
	}()

	res, err := http.Get("http://" + ln.Addr().String())
	require.NoError(t, err)
	require.NoError(t, res.Body.Close())
	assert.Equal(t, http.StatusNotFound, res.StatusCode)

	cancel()
	select {
	case err := <-done:
		assert.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("serve did not stop")
	}
}

func TestListenNamesTheVariable(t *testing.T) {
	t.Parallel()

	busy, err := server.Listen("127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, busy.Close()) })

	for name, addr := range map[string]string{
		"a port in use":            busy.Addr().String(),
		"an unresolvable host":     "foo.invalid:8080",
		"an impossible IP address": "256.256.256.256:80",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := server.Listen(addr)

			assert.ErrorContains(t, err, "ADDR")
		})
	}
}
