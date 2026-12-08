package middleware_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	middleware "github.com/yorhood/go-patterns/03-middleware"
)

// tag records when it is entered and left, to make the onion visible.
func tag(name string, events *[]string) middleware.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			*events = append(*events, name+":in")
			next.ServeHTTP(w, r)
			*events = append(*events, name+":out")
		})
	}
}

func TestChainRunsLikeAnOnion(t *testing.T) {
	var events []string
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		events = append(events, "handler")
	})

	h := middleware.Chain(handler, tag("A", &events), tag("B", &events), tag("C", &events))
	do(h, http.MethodGet, "/", "")

	got := strings.Join(events, " ")
	want := "A:in B:in C:in handler C:out B:out A:out"
	if got != want {
		t.Fatalf("order = %q\nwant    %q", got, want)
	}
}

func TestChainWithoutMiddlewareBehavesLikeTheHandler(t *testing.T) {
	rec := do(middleware.Chain(okHandler), http.MethodGet, "/", "")
	if rec.Code != http.StatusOK || rec.Body.String() != "ok" {
		t.Fatalf("got %d %q, want 200 \"ok\"", rec.Code, rec.Body.String())
	}
}

func TestChainIgnoresNilMiddleware(t *testing.T) {
	var events []string
	h := middleware.Chain(okHandler, nil, tag("A", &events), nil)
	do(h, http.MethodGet, "/", "")

	if got := strings.Join(events, " "); got != "A:in A:out" {
		t.Fatalf("events = %q, want %q", got, "A:in A:out")
	}
}

func TestLoggingRecordsTheFinalStatus(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		want    string
	}{
		{
			"implicit 200",
			func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("x")) },
			"status=200",
		},
		{
			"no write at all",
			func(w http.ResponseWriter, r *http.Request) {},
			"status=200",
		},
		{
			"explicit 201",
			func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusCreated) },
			"status=201",
		},
		{
			"first WriteHeader wins",
			func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusAccepted)
				w.WriteHeader(http.StatusTeapot)
			},
			"status=202",
		},
		{
			"1xx is not the final status",
			func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusEarlyHints)
				w.WriteHeader(http.StatusNoContent)
			},
			"status=204",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			h := middleware.Chain(tt.handler, middleware.Logging(newLogger(&buf)))
			do(h, http.MethodGet, "/x", "")

			if !strings.Contains(buf.String(), tt.want) {
				t.Fatalf("log = %q, want it to contain %q", buf.String(), tt.want)
			}
		})
	}
}

// Wrapping the ResponseWriter must not hide http.Flusher and friends.
func TestLoggingKeepsResponseControllerWorking(t *testing.T) {
	var flushErr error
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("chunk"))
		flushErr = http.NewResponseController(w).Flush()
	})

	var buf bytes.Buffer
	h := middleware.Chain(handler, middleware.Logging(newLogger(&buf)))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if flushErr != nil {
		t.Fatalf("Flush through the wrapper failed: %v", flushErr)
	}
	if !rec.Flushed {
		t.Fatal("the flush never reached the underlying writer")
	}
}

func TestRecoverTurnsPanicInto500(t *testing.T) {
	var buf bytes.Buffer
	boom := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	})

	h := middleware.Chain(boom, middleware.Recover(newLogger(&buf)))
	rec := do(h, http.MethodGet, "/boom", "")

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if !strings.Contains(buf.String(), "panic=boom") {
		t.Fatalf("log = %q, want it to mention the panic", buf.String())
	}
}

func TestRecoverLetsErrAbortHandlerThrough(t *testing.T) {
	abort := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic(http.ErrAbortHandler)
	})
	h := middleware.Chain(abort, middleware.Recover(nil))

	defer func() {
		if v := recover(); v != http.ErrAbortHandler {
			t.Fatalf("recovered %v, want http.ErrAbortHandler", v)
		}
	}()
	do(h, http.MethodGet, "/", "")
	t.Fatal("expected a panic")
}

func TestRequireToken(t *testing.T) {
	tests := []struct {
		name       string
		configured string
		header     string
		wantStatus int
	}{
		{"valid token", "s3cret", "Bearer s3cret", http.StatusOK},
		{"scheme is case-insensitive", "s3cret", "bearer s3cret", http.StatusOK},
		{"missing header", "s3cret", "", http.StatusUnauthorized},
		{"wrong token", "s3cret", "Bearer nope", http.StatusUnauthorized},
		{"wrong scheme", "s3cret", "Basic s3cret", http.StatusUnauthorized},
		{"scheme only", "s3cret", "Bearer ", http.StatusUnauthorized},
		{"empty configured token fails closed", "", "Bearer ", http.StatusUnauthorized},
		{"empty configured token, any header", "", "Bearer anything", http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
			})

			h := middleware.Chain(next, middleware.RequireToken(tt.configured))
			rec := do(h, http.MethodGet, "/", tt.header)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if wantCalled := tt.wantStatus == http.StatusOK; called != wantCalled {
				t.Fatalf("next handler called = %v, want %v", called, wantCalled)
			}
			if tt.wantStatus == http.StatusUnauthorized && rec.Header().Get("WWW-Authenticate") == "" {
				t.Fatal("a 401 must carry a WWW-Authenticate header")
			}
		})
	}
}

// The reason the order must stay explicit: it changes what you observe.
func TestOrderChangesWhatIsLogged(t *testing.T) {
	auth := middleware.RequireToken("s3cret")

	t.Run("logging outside auth sees the 401", func(t *testing.T) {
		var buf bytes.Buffer
		h := middleware.Chain(okHandler, middleware.Logging(newLogger(&buf)), auth)
		do(h, http.MethodGet, "/private", "")

		if !strings.Contains(buf.String(), "status=401") {
			t.Fatalf("log = %q, want a status=401 line", buf.String())
		}
	})

	t.Run("logging inside auth never sees rejected requests", func(t *testing.T) {
		var buf bytes.Buffer
		h := middleware.Chain(okHandler, auth, middleware.Logging(newLogger(&buf)))
		do(h, http.MethodGet, "/private", "")

		if buf.Len() != 0 {
			t.Fatalf("log = %q, want nothing", buf.String())
		}
	})

	t.Run("logging outside recover sees the 500", func(t *testing.T) {
		var buf bytes.Buffer
		boom := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { panic("boom") })
		h := middleware.Chain(boom, middleware.Logging(newLogger(&buf)), middleware.Recover(newLogger(&bytes.Buffer{})))
		do(h, http.MethodGet, "/boom", "")

		if !strings.Contains(buf.String(), "status=500") {
			t.Fatalf("log = %q, want a status=500 line", buf.String())
		}
	})
}
