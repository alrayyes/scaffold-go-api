package server_test

import (
	"context"
	"net"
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

// inFlight starts Serve, sends it a request and returns once the handler holds
// it. The handler answers when release is closed.
func inFlight(t *testing.T, drain time.Duration) (cancel context.CancelFunc, release chan struct{}, status chan int, done chan error) {
	t.Helper()
	ln, err := server.Listen("127.0.0.1:0")
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	entered := make(chan struct{})
	release, status, done = make(chan struct{}), make(chan int, 1), make(chan error, 1)
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(entered)
		<-release
		w.WriteHeader(http.StatusNoContent)
	})
	go func() { done <- server.Serve(ctx, ln, handler, drain) }()
	go func() {
		res, err := http.Get("http://" + ln.Addr().String())
		if err != nil {
			status <- 0
			return
		}
		_ = res.Body.Close()
		status <- res.StatusCode
	}()

	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("the request never reached the handler")
	}
	return cancel, release, status, done
}

func TestServeDrains(t *testing.T) {
	t.Parallel()

	t.Run("waits for a request in flight", func(t *testing.T) {
		t.Parallel()
		cancel, release, status, done := inFlight(t, 5*time.Second)

		cancel()
		select {
		case <-done:
			t.Fatal("serve returned with a request in flight")
		case <-time.After(200 * time.Millisecond):
		}
		close(release)

		assert.Equal(t, http.StatusNoContent, <-status)
		assert.NoError(t, <-done)
	})

	// A preconnect or a TCP probe: a connection with no request on it.
	t.Run("stops cleanly with a silent connection open", func(t *testing.T) {
		t.Parallel()
		ln, err := server.Listen("127.0.0.1:0")
		require.NoError(t, err)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		done := make(chan error, 1)
		go func() { done <- server.Serve(ctx, ln, http.NotFoundHandler(), 5*time.Second) }()

		silent, err := net.Dial("tcp", ln.Addr().String())
		require.NoError(t, err)
		defer func() { _ = silent.Close() }()
		// Connections are accepted in order, so once this one is answered the
		// silent one is the server's too.
		res, err := http.Get("http://" + ln.Addr().String())
		require.NoError(t, err)
		require.NoError(t, res.Body.Close())

		cancel()

		assert.NoError(t, <-done)
	})

	t.Run("reports a request that outlasts the drain", func(t *testing.T) {
		t.Parallel()
		cancel, release, _, done := inFlight(t, 50*time.Millisecond)
		defer close(release)

		cancel()

		assert.ErrorIs(t, <-done, context.DeadlineExceeded)
	})
}
