// Package server demonstrates the Functional Options pattern.
//
// Required arguments stay positional (the compiler enforces them).
// Everything optional is an Option: a small function that tweaks the Server
// after sensible defaults have been applied. Adding a new option never breaks
// existing callers.
package server

import (
	"errors"
	"fmt"
	"log/slog"
	"time"
)

// Defaults applied before any Option runs.
const (
	DefaultTimeout  = 30 * time.Second
	DefaultMaxConns = 100
)

var (
	// ErrEmptyAddr is returned by New when the required address is empty.
	ErrEmptyAddr = errors.New("server: address is required")

	// ErrInvalidOption wraps every error returned by an Option.
	ErrInvalidOption = errors.New("server: invalid option")
)

// Server is a configured server. It only holds configuration: the pattern is
// the point here, not the networking.
type Server struct {
	addr     string
	timeout  time.Duration
	maxConns int
	logger   *slog.Logger
}

// Option configures a Server. It may reject an invalid value by returning an
// error, which New reports to the caller.
type Option func(*Server) error

// New builds a Server listening on addr (required).
//
// Defaults are applied first, then each Option in order: the last option wins
// when two touch the same field, and the first error stops the construction.
// A nil Option is ignored.
func New(addr string, opts ...Option) (*Server, error) {
	if addr == "" {
		return nil, ErrEmptyAddr
	}

	s := &Server{
		addr:     addr,
		timeout:  DefaultTimeout,
		maxConns: DefaultMaxConns,
		logger:   slog.Default(),
	}

	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(s); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// WithTimeout sets the request timeout. It must be positive.
func WithTimeout(d time.Duration) Option {
	return func(s *Server) error {
		if d <= 0 {
			return fmt.Errorf("%w: timeout must be positive, got %s", ErrInvalidOption, d)
		}
		s.timeout = d
		return nil
	}
}

// WithMaxConns sets the maximum number of concurrent connections.
// It must be at least 1.
func WithMaxConns(n int) Option {
	return func(s *Server) error {
		if n < 1 {
			return fmt.Errorf("%w: max connections must be at least 1, got %d", ErrInvalidOption, n)
		}
		s.maxConns = n
		return nil
	}
}

// WithLogger sets the logger. It must not be nil.
func WithLogger(l *slog.Logger) Option {
	return func(s *Server) error {
		if l == nil {
			return fmt.Errorf("%w: logger must not be nil", ErrInvalidOption)
		}
		s.logger = l
		return nil
	}
}

// Addr returns the listening address.
func (s *Server) Addr() string { return s.addr }

// Timeout returns the request timeout.
func (s *Server) Timeout() time.Duration { return s.timeout }

// MaxConns returns the maximum number of concurrent connections.
func (s *Server) MaxConns() int { return s.maxConns }

// Logger returns the logger.
func (s *Server) Logger() *slog.Logger { return s.logger }
