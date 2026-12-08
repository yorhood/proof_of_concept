package server_test

import (
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	server "github.com/yorhood/go-patterns/02-functional-options"
)

func TestNewAppliesDefaults(t *testing.T) {
	s, err := server.New(":8080")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Addr() != ":8080" {
		t.Errorf("Addr() = %q, want :8080", s.Addr())
	}
	if s.Timeout() != server.DefaultTimeout {
		t.Errorf("Timeout() = %s, want %s", s.Timeout(), server.DefaultTimeout)
	}
	if s.MaxConns() != server.DefaultMaxConns {
		t.Errorf("MaxConns() = %d, want %d", s.MaxConns(), server.DefaultMaxConns)
	}
	if s.Logger() == nil {
		t.Error("Logger() must default to a non-nil logger")
	}
}

func TestNewAppliesOptions(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	s, err := server.New(":8080",
		server.WithTimeout(5*time.Second),
		server.WithMaxConns(10),
		server.WithLogger(logger),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Timeout() != 5*time.Second {
		t.Errorf("Timeout() = %s, want 5s", s.Timeout())
	}
	if s.MaxConns() != 10 {
		t.Errorf("MaxConns() = %d, want 10", s.MaxConns())
	}
	if s.Logger() != logger {
		t.Error("Logger() is not the logger passed to WithLogger")
	}
}

func TestOptionsApplyInOrderLastWins(t *testing.T) {
	s, err := server.New(":8080",
		server.WithMaxConns(10),
		server.WithMaxConns(20),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.MaxConns() != 20 {
		t.Fatalf("MaxConns() = %d, want 20 (last option wins)", s.MaxConns())
	}
}

func TestNewRejectsEmptyAddr(t *testing.T) {
	s, err := server.New("")
	if !errors.Is(err, server.ErrEmptyAddr) {
		t.Fatalf("err = %v, want ErrEmptyAddr", err)
	}
	if s != nil {
		t.Fatal("Server must be nil when New fails")
	}
}

func TestInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		opt  server.Option
	}{
		{"zero timeout", server.WithTimeout(0)},
		{"negative timeout", server.WithTimeout(-time.Second)},
		{"zero max conns", server.WithMaxConns(0)},
		{"negative max conns", server.WithMaxConns(-5)},
		{"nil logger", server.WithLogger(nil)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := server.New(":8080", tt.opt)
			if !errors.Is(err, server.ErrInvalidOption) {
				t.Fatalf("err = %v, want ErrInvalidOption", err)
			}
			if s != nil {
				t.Fatal("Server must be nil when an option fails")
			}
		})
	}
}

func TestFirstErrorStopsConstruction(t *testing.T) {
	laterRan := false
	later := func(*server.Server) error {
		laterRan = true
		return nil
	}

	_, err := server.New(":8080", server.WithMaxConns(0), later)
	if !errors.Is(err, server.ErrInvalidOption) {
		t.Fatalf("err = %v, want ErrInvalidOption", err)
	}
	if laterRan {
		t.Fatal("options after the failing one must not run")
	}
}

func TestNilOptionIsIgnored(t *testing.T) {
	s, err := server.New(":8080", nil, server.WithMaxConns(7), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.MaxConns() != 7 {
		t.Fatalf("MaxConns() = %d, want 7", s.MaxConns())
	}
}

// Options are plain values: a preset can be built once and reused safely.
func TestPresetsAreReusable(t *testing.T) {
	preset := []server.Option{
		server.WithTimeout(2 * time.Second),
		server.WithMaxConns(5),
	}

	for i := 0; i < 3; i++ {
		s, err := server.New(":8080", preset...)
		if err != nil {
			t.Fatalf("call %d: unexpected error: %v", i, err)
		}
		if s.Timeout() != 2*time.Second || s.MaxConns() != 5 {
			t.Fatalf("call %d: got (%s, %d), want (2s, 5)", i, s.Timeout(), s.MaxConns())
		}
	}
}

// A custom option written OUTSIDE the package works too: Option is just a func.
func TestCustomOptionFromACaller(t *testing.T) {
	withHalfMaxConns := func(s *server.Server) error {
		return server.WithMaxConns(s.MaxConns() / 2)(s)
	}

	s, err := server.New(":8080", withHalfMaxConns)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.MaxConns() != server.DefaultMaxConns/2 {
		t.Fatalf("MaxConns() = %d, want %d", s.MaxConns(), server.DefaultMaxConns/2)
	}
}
