package middleware_test

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	middleware "github.com/yorhood/go-patterns/03-middleware"
)

// nopWriter is a ResponseWriter that costs nothing, to isolate the middleware.
type nopWriter struct{ h http.Header }

func (w *nopWriter) Header() http.Header         { return w.h }
func (w *nopWriter) Write(b []byte) (int, error) { return len(b), nil }
func (w *nopWriter) WriteHeader(int)             {}

// noop is the cheapest possible middleware: it only calls the next handler.
func noop(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
	})
}

func serve(b *testing.B, h http.Handler) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer s3cret")
	w := &nopWriter{h: http.Header{}}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		h.ServeHTTP(w, req)
	}
}

func BenchmarkNoMiddleware(b *testing.B) {
	serve(b, okHandler)
}

// Cost of the wrapping itself: one extra function call per layer.
func BenchmarkNoopLayers(b *testing.B) {
	for _, n := range []int{1, 5, 10} {
		b.Run(fmt.Sprintf("%d", n), func(b *testing.B) {
			mws := make([]middleware.Middleware, n)
			for i := range mws {
				mws[i] = noop
			}
			serve(b, middleware.Chain(okHandler, mws...))
		})
	}
}

// The real stack. Most of the cost is the logging itself, not the layering.
func BenchmarkRealStack(b *testing.B) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := middleware.Chain(okHandler,
		middleware.Logging(logger),
		middleware.Recover(logger),
		middleware.RequireToken("s3cret"),
	)
	serve(b, h)
}
