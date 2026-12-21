package api_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	scaffoldgoapi "github.com/alrayyes/scaffold-go-api/internal/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var errSecret = errors.New("dial tcp db.internal:5432: connection refused")

// captureLogs points slog's default logger at a buffer for one test, so no
// test that calls it may run in parallel.
func captureLogs(t *testing.T) *strings.Builder {
	t.Helper()

	logs := &strings.Builder{}
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })

	return logs
}

func serve(t *testing.T, h http.Handler, method, path string) (*httptest.ResponseRecorder, scaffoldgoapi.Problem) {
	t.Helper()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))

	var body scaffoldgoapi.Problem
	require.Equal(t, "application/problem+json", rec.Header().Get("Content-Type"))
	require.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))

	return rec, body
}

func TestUnroutedRequestsAnswerProblems(t *testing.T) {
	mux := scaffoldgoapi.NewMux(nil)

	t.Run("unknown path is a 404 problem", func(t *testing.T) {
		rec, body := serve(t, mux, http.MethodGet, "/nope")

		assert.Equal(t, http.StatusNotFound, rec.Code)
		assert.Equal(t, scaffoldgoapi.Problem{
			Type: "about:blank", Title: "Not Found", Status: http.StatusNotFound, Detail: "no such resource",
		}, body)
	})

	t.Run("wrong method is a 405 problem that keeps Allow", func(t *testing.T) {
		rec, body := serve(t, mux, http.MethodPost, "/healthz")

		assert.Equal(t, http.StatusMethodNotAllowed, rec.Code)
		assert.Equal(t, http.StatusMethodNotAllowed, body.Status)
		assert.Contains(t, rec.Header().Get("Allow"), http.MethodGet)
	})
}

func TestUncleanPathIsStillRedirected(t *testing.T) {
	rec := httptest.NewRecorder()

	scaffoldgoapi.NewMux(nil).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "//healthz", nil))

	assert.Equal(t, http.StatusTemporaryRedirect, rec.Code)
	assert.Equal(t, "/healthz", rec.Header().Get("Location"))
}

func TestUnexpectedFailures(t *testing.T) {
	failures := map[string]scaffoldgoapi.HandlerFunc{
		"returned error": func(http.ResponseWriter, *http.Request) error {
			return fmt.Errorf("load widget: %w", errSecret)
		},
		"panic": func(http.ResponseWriter, *http.Request) error {
			panic(errSecret)
		},
	}

	for name, handler := range failures {
		t.Run(name+" answers a generic 500 problem", func(t *testing.T) {
			captureLogs(t)

			rec, body := serve(t, handler, http.MethodGet, "/")

			assert.Equal(t, http.StatusInternalServerError, rec.Code)
			assert.Equal(t, "Internal Server Error", body.Title)
			assert.Equal(t, "an unexpected error occurred", body.Detail)
			assert.NotContains(t, rec.Body.String(), "db.internal")
		})

		t.Run(name+" is logged once with its cause and request id", func(t *testing.T) {
			logs := captureLogs(t)

			_, body := serve(t, handler, http.MethodGet, "/")

			require.NotEmpty(t, body.RequestID)
			assert.Equal(t, 1, strings.Count(logs.String(), "\n"))
			assert.Contains(t, logs.String(), errSecret.Error())
			assert.Contains(t, logs.String(), body.RequestID)
		})
	}
}

func TestExpectedProblemIsNotLogged(t *testing.T) {
	logs := captureLogs(t)
	handler := scaffoldgoapi.HandlerFunc(func(http.ResponseWriter, *http.Request) error {
		return &scaffoldgoapi.Problem{
			Type: "about:blank", Title: "Not Found", Status: http.StatusNotFound, Detail: "gone",
		}
	})

	rec, _ := serve(t, handler, http.MethodGet, "/")

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.Empty(t, logs.String())
}

func TestServerProblemIsLoggedWithItsCause(t *testing.T) {
	logs := captureLogs(t)
	returned := &scaffoldgoapi.Problem{
		Type: "about:blank", Title: "Bad Gateway", Status: http.StatusBadGateway, Detail: "upstream failed",
	}
	handler := scaffoldgoapi.HandlerFunc(func(http.ResponseWriter, *http.Request) error {
		return fmt.Errorf("%w: %w", errSecret, returned)
	})

	rec, body := serve(t, handler, http.MethodGet, "/")

	assert.Equal(t, http.StatusBadGateway, rec.Code)
	assert.NotContains(t, rec.Body.String(), "db.internal")
	assert.Equal(t, "upstream failed", body.Detail)
	assert.Contains(t, logs.String(), errSecret.Error())
	require.NotEmpty(t, body.RequestID)
	assert.Contains(t, logs.String(), body.RequestID)
	assert.Empty(t, returned.RequestID, "the caller's problem must not be changed")
}

func TestInformationalStatusDoesNotStartTheResponse(t *testing.T) {
	captureLogs(t)

	server := httptest.NewServer(scaffoldgoapi.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) error {
		w.WriteHeader(http.StatusEarlyHints)

		return errSecret
	}))
	defer server.Close()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL, nil)
	require.NoError(t, err)
	resp, err := server.Client().Do(req)
	require.NoError(t, err)

	defer func() { _ = resp.Body.Close() }()

	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	assert.Equal(t, "application/problem+json", resp.Header.Get("Content-Type"))
}

func TestFailureAfterAFlushAbortsTheResponse(t *testing.T) {
	flushes := map[string]func(http.ResponseWriter){
		"through http.Flusher": func(w http.ResponseWriter) {
			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}
		},
		"through http.ResponseController": func(w http.ResponseWriter) {
			_ = http.NewResponseController(w).Flush()
		},
	}

	for name, flush := range flushes {
		t.Run(name, func(t *testing.T) {
			captureLogs(t)

			handler := scaffoldgoapi.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) error {
				flush(w)

				return errSecret
			})
			rec := httptest.NewRecorder()

			assert.PanicsWithValue(t, http.ErrAbortHandler, func() {
				handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
			})
			assert.True(t, rec.Flushed)
			assert.Empty(t, rec.Body.String())
		})
	}
}

func TestFailureAfterTheResponseStartedAbortsIt(t *testing.T) {
	logs := captureLogs(t)
	handler := scaffoldgoapi.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) error {
		w.WriteHeader(http.StatusOK)

		return errSecret
	})
	rec := httptest.NewRecorder()

	assert.PanicsWithValue(t, http.ErrAbortHandler, func() {
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	})
	assert.Empty(t, rec.Body.String())
	assert.Contains(t, logs.String(), errSecret.Error())
}
