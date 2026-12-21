package api

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
)

// Problem is an RFC 9457 problem detail, the body of every error response.
// Matches components.schemas.Problem in api/openapi.yaml. A handler returns
// one for a failure the contract expects.
type Problem struct {
	Type      string `json:"type"`
	Title     string `json:"title"`
	Status    int    `json:"status"`
	Detail    string `json:"detail"`
	RequestID string `json:"request_id,omitempty"`
}

func (p *Problem) Error() string { return p.Detail }

// newProblem is a problem whose status code says all there is to say about its
// kind, which RFC 9457 spells "about:blank".
func newProblem(status int, detail string) *Problem {
	return &Problem{Type: "about:blank", Title: http.StatusText(status), Status: status, Detail: detail}
}

func writeProblem(w http.ResponseWriter, p *Problem) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(p.Status)
	_ = json.NewEncoder(w).Encode(p)
}

var errPanic = errors.New("panic")

// HandlerFunc is a handler that returns its failure instead of answering it.
// It's the one place errors turn into responses and get logged: a *Problem is
// answered as written, while any other error, or a panic, answers a generic 500
// and keeps the cause in the log.
type HandlerFunc func(w http.ResponseWriter, r *http.Request) error

// ServeHTTP runs f and answers whatever it failed with.
func (f HandlerFunc) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	tracked := &trackingWriter{ResponseWriter: w}

	defer func() {
		switch v := recover(); v {
		case nil:
		case http.ErrAbortHandler:
			panic(v)
		default:
			fail(tracked, r, fmt.Errorf("%w: %v", errPanic, v), slog.String("stack", string(debug.Stack())))
		}
	}()

	if err := f(tracked, r); err != nil {
		fail(tracked, r, err)
	}
}

// fail answers err and, where it's the server's fault, logs it once.
func fail(w *trackingWriter, r *http.Request, err error, attrs ...slog.Attr) {
	problem, expected := errors.AsType[*Problem](err)
	if !expected {
		problem = newProblem(http.StatusInternalServerError, "an unexpected error occurred")
	}

	if problem.Status >= http.StatusInternalServerError {
		problem = withRequestID(problem)
	}

	if problem.Status >= http.StatusInternalServerError || w.started {
		attrs = append(attrs,
			slog.String("method", r.Method),
			slog.String("route", r.Pattern),
			slog.Int("status", problem.Status),
			slog.String("request_id", problem.RequestID),
			slog.Any("error", err),
		)
		slog.LogAttrs(r.Context(), slog.LevelError, "request failed", attrs...)
	}

	// Too late for a problem body: drop the connection so the client doesn't
	// take a partial response for a whole one.
	if w.started {
		panic(http.ErrAbortHandler)
	}

	writeProblem(w, problem)
}

// withRequestID gives p an id to find its log line by. It copies, because the
// handler may hand out the same *Problem to every request.
func withRequestID(p *Problem) *Problem {
	if p.RequestID != "" {
		return p
	}

	identified := *p
	identified.RequestID = rand.Text()

	return &identified
}

// trackingWriter records whether a response has started.
type trackingWriter struct {
	http.ResponseWriter

	started bool
}

func (w *trackingWriter) WriteHeader(status int) {
	// A 1xx is only a heads-up, apart from 101, which hands the connection over.
	if status >= http.StatusOK || status == http.StatusSwitchingProtocols {
		w.started = true
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *trackingWriter) Write(b []byte) (int, error) {
	w.started = true

	return w.ResponseWriter.Write(b) //nolint:wrapcheck // a pass-through writer keeps the error as it is
}

// FlushError sends what's buffered, which starts the response. It's what
// http.ResponseController calls.
func (w *trackingWriter) FlushError() error {
	err := http.NewResponseController(w.ResponseWriter).Flush()
	if !errors.Is(err, http.ErrNotSupported) {
		w.started = true
	}

	return err //nolint:wrapcheck // a pass-through writer keeps the error as it is
}

// Flush keeps streaming handlers, which assert http.Flusher, working.
func (w *trackingWriter) Flush() { _ = w.FlushError() }

// Unwrap lets http.ResponseController reach the underlying writer.
func (w *trackingWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// problemRoutes answers the requests mux has no route for, which it would
// otherwise answer in plain text.
func problemRoutes(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fallback, pattern := mux.Handler(r)
		if pattern != "" {
			mux.ServeHTTP(w, r)

			return
		}

		// Let the mux decide between 404, 405 and a redirect, then rewrite
		// only the errors.
		probe := &probeWriter{header: http.Header{}}
		fallback.ServeHTTP(probe, r)

		var detail string
		switch probe.status {
		case http.StatusNotFound:
			detail = "no such resource"
		case http.StatusMethodNotAllowed:
			detail = "method not allowed for this resource"
			w.Header().Set("Allow", probe.header.Get("Allow"))
		default:
			mux.ServeHTTP(w, r)

			return
		}
		writeProblem(w, newProblem(probe.status, detail))
	})
}

// probeWriter keeps a response's status and headers and drops its body.
type probeWriter struct {
	header http.Header
	status int
}

func (w *probeWriter) Header() http.Header         { return w.header }
func (w *probeWriter) WriteHeader(status int)      { w.status = status }
func (w *probeWriter) Write(b []byte) (int, error) { return len(b), nil }
