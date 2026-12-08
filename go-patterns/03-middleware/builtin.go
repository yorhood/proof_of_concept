package middleware

import (
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// Logging logs one line per request, once the response is complete: method,
// path, final status code and duration.
//
// Place it OUTSIDE Recover and RequireToken so that it sees their responses
// (401, and panics turned into 500). A nil logger falls back to slog.Default().
func Logging(logger *slog.Logger) Middleware {
	if logger == nil {
		logger = slog.Default()
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

			next.ServeHTTP(rec, r)

			logger.Info("request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", rec.status,
				"duration", time.Since(start),
			)
		})
	}
}

// Recover turns a panic in the next handlers into a 500 response and logs it,
// so one bad request cannot take the whole goroutine down.
//
// http.ErrAbortHandler is re-panicked: it is the standard way for a handler to
// abort a response on purpose, and net/http knows how to deal with it.
// A nil logger falls back to slog.Default().
func Recover(logger *slog.Logger) Middleware {
	if logger == nil {
		logger = slog.Default()
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				v := recover()
				if v == nil {
					return
				}
				if v == http.ErrAbortHandler {
					panic(v)
				}
				logger.Error("panic recovered",
					"method", r.Method,
					"path", r.URL.Path,
					"panic", fmt.Sprint(v),
				)
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			}()
			next.ServeHTTP(w, r)
		})
	}
}

const bearerPrefix = "Bearer "

// RequireToken rejects requests that do not carry "Authorization: Bearer <token>"
// with a 401, before the next handler runs.
//
// It fails closed: an empty configured token rejects every request. Tokens are
// compared in constant time (on their SHA-256 digests, so the length does not
// leak either).
func RequireToken(token string) Middleware {
	want := sha256.Sum256([]byte(token))

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			if token == "" || len(h) <= len(bearerPrefix) || !strings.EqualFold(h[:len(bearerPrefix)], bearerPrefix) {
				unauthorized(w)
				return
			}

			got := sha256.Sum256([]byte(h[len(bearerPrefix):]))
			if subtle.ConstantTimeCompare(got[:], want[:]) != 1 {
				unauthorized(w)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
}

// statusRecorder remembers the status code written by the handler.
type statusRecorder struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func (r *statusRecorder) WriteHeader(code int) {
	// 1xx informational responses (except 101) are not the final status.
	if !r.wroteHeader && (code < 100 || code > 199 || code == http.StatusSwitchingProtocols) {
		r.status, r.wroteHeader = code, true
	}
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	r.wroteHeader = true // an implicit 200 is already recorded
	return r.ResponseWriter.Write(b)
}

// Unwrap lets http.ResponseController (Go 1.20+) reach the original writer, so
// wrapping does not silently hide Flusher, Hijacker and friends.
func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}
