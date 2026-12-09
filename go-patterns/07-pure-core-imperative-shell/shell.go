// Package invites is the IMPERATIVE SHELL around the pure core.
//
// The shell does everything the core is forbidden to do: read the clock,
// generate random tokens, talk to the store, send notifications, log. It is
// deliberately thin and always follows the same three steps:
//
//  1. GATHER   read the world: now := clock.Now(), a token, a record from the store
//  2. DECIDE   call the pure core with those values (no side effect)
//  3. ACT      perform the effects the decision calls for: save, notify
//
// It composes the series: the Service is built with Functional Options
// (pattern 2), its dependencies are interfaces a plain function can satisfy
// (pattern 4: ClockFunc, TokenFunc, notify.NotifierFunc), and Logged is a
// higher-order wrapper (pattern 3).
package invites

import (
	"cmp"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	notify "github.com/yorhood/go-patterns/04-function-as-interface"
	"github.com/yorhood/go-patterns/07-pure-core-imperative-shell/core"
)

// ErrNotFound is returned when no invite matches a token.
var ErrNotFound = errors.New("invites: invite not found")

// Clock is where the shell gets the current time. A function can be one.
type Clock interface{ Now() time.Time }

// ClockFunc adapts a function to Clock (pattern 4).
type ClockFunc func() time.Time

// Now calls f.
func (f ClockFunc) Now() time.Time { return f() }

// TokenSource is where the shell gets randomness.
type TokenSource interface{ Token() (string, error) }

// TokenFunc adapts a function to TokenSource (pattern 4).
type TokenFunc func() (string, error)

// Token calls f.
func (f TokenFunc) Token() (string, error) { return f() }

// Store persists invites. It has three methods, so a function cannot stand in
// for it (see pattern 4): a real implementation is a struct, like MemoryStore.
type Store interface {
	Save(inv core.Invite) error
	Get(token string) (core.Invite, error)
	All() ([]core.Invite, error)
}

// The ONLY places that touch the real clock and real randomness.
type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }

func randomToken() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("invites: generating a token: %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}

// Service wires the core to the outside world.
type Service struct {
	store    Store
	clock    Clock
	tokens   TokenSource
	notifier notify.Notifier
	ttl      time.Duration

	// Business rules live in the core, but ATOMICITY is a shell concern:
	// "load, decide, save" must not interleave for the same invite.
	// This mutex is enough for one process; a database needs a conditional update.
	redeemMu sync.Mutex
}

// Option configures a Service (pattern 2).
type Option func(*Service) error

// WithClock sets the clock. It must not be nil.
func WithClock(c Clock) Option {
	return func(s *Service) error {
		if c == nil {
			return errors.New("invites: clock must not be nil")
		}
		s.clock = c
		return nil
	}
}

// WithTokenSource sets the source of tokens. It must not be nil.
func WithTokenSource(t TokenSource) Option {
	return func(s *Service) error {
		if t == nil {
			return errors.New("invites: token source must not be nil")
		}
		s.tokens = t
		return nil
	}
}

// WithNotifier sets the notifier. It must not be nil.
func WithNotifier(n notify.Notifier) Option {
	return func(s *Service) error {
		if n == nil {
			return errors.New("invites: notifier must not be nil")
		}
		s.notifier = n
		return nil
	}
}

// WithTTL sets how long an invite stays valid. It must be positive.
func WithTTL(d time.Duration) Option {
	return func(s *Service) error {
		if d <= 0 {
			return fmt.Errorf("invites: ttl must be positive, got %s", d)
		}
		s.ttl = d
		return nil
	}
}

// DefaultTTL is how long an invite is valid unless WithTTL says otherwise.
const DefaultTTL = 72 * time.Hour

// NewService builds a Service on top of store. Real dependencies are the
// defaults: the system clock, crypto/rand tokens, and a notifier that does
// nothing. Tests and programs override them with options.
func NewService(store Store, opts ...Option) (*Service, error) {
	if store == nil {
		return nil, errors.New("invites: store is required")
	}
	s := &Service{
		store:    store,
		clock:    systemClock{},
		tokens:   TokenFunc(randomToken),
		notifier: notify.NotifierFunc(func(to, msg string) error { return nil }),
		ttl:      DefaultTTL,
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

// Invite issues an invitation for email and notifies the recipient.
//
// If the notification fails, the invite IS saved: the error tells the caller
// it was not delivered, and it can be resent.
func (s *Service) Invite(email string) (core.Invite, error) {
	// 1. GATHER
	now := s.clock.Now()
	token, err := s.tokens.Token()
	if err != nil {
		return core.Invite{}, err
	}

	// 2. DECIDE (pure)
	inv, err := core.Issue(core.IssueRequest{Email: email, TTL: s.ttl}, now, token).Get()
	if err != nil {
		return core.Invite{}, err
	}

	// 3. ACT
	if err := s.store.Save(inv); err != nil {
		return core.Invite{}, fmt.Errorf("invites: saving invite: %w", err)
	}
	if err := s.notifier.Notify(inv.Email, "You are invited. Your code: "+inv.Token); err != nil {
		return inv, fmt.Errorf("invites: invite saved but not delivered: %w", err)
	}
	return inv, nil
}

// Redeem marks the invite with this token as used by `by`.
func (s *Service) Redeem(token, by string) (core.Invite, error) {
	s.redeemMu.Lock()
	defer s.redeemMu.Unlock()

	// 1. GATHER
	now := s.clock.Now()
	inv, err := s.store.Get(token)
	if err != nil {
		return core.Invite{}, err
	}

	// 2. DECIDE (pure)
	next, err := core.Redeem(inv, by, now)
	if err != nil {
		return core.Invite{}, err
	}

	// 3. ACT
	if err := s.store.Save(next); err != nil {
		return core.Invite{}, fmt.Errorf("invites: saving redeemed invite: %w", err)
	}
	return next, nil
}

// SendReminders notifies the owners of pending invites that expire within
// `within`, and returns how many reminders were sent.
func (s *Service) SendReminders(within time.Duration) (int, error) {
	// 1. GATHER
	now := s.clock.Now()
	all, err := s.store.All()
	if err != nil {
		return 0, err
	}

	// 2. DECIDE (pure)
	due := core.DueReminders(all, now, within)

	// 3. ACT
	sent := 0
	for _, email := range due {
		if err := s.notifier.Notify(email, "Your invitation expires soon."); err != nil {
			return sent, fmt.Errorf("invites: reminding %d of %d: %w", sent+1, len(due), err)
		}
		sent++
	}
	return sent, nil
}

// MemoryStore is an in-memory Store: a struct, because a real store holds state.
type MemoryStore struct {
	mu      sync.RWMutex
	invites map[string]core.Invite // by token
}

// NewMemoryStore returns an empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{invites: make(map[string]core.Invite)}
}

// Save stores (or replaces) the invite, keyed by its token.
func (m *MemoryStore) Save(inv core.Invite) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.invites[inv.Token] = inv // Invite is a flat value: stored as a copy
	return nil
}

// Get returns the invite with this token, or ErrNotFound.
func (m *MemoryStore) Get(token string) (core.Invite, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	inv, ok := m.invites[token]
	if !ok {
		return core.Invite{}, ErrNotFound
	}
	return inv, nil
}

// All returns every invite, oldest first (then by token, for a stable order:
// map iteration order is random, and the core must never see that randomness).
func (m *MemoryStore) All() ([]core.Invite, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	out := make([]core.Invite, 0, len(m.invites))
	for _, inv := range m.invites {
		out = append(out, inv)
	}
	slices.SortFunc(out, func(a, b core.Invite) int {
		if c := a.IssuedAt.Compare(b.IssuedAt); c != 0 {
			return c
		}
		return cmp.Compare(a.Token, b.Token)
	})
	return out, nil
}

// Logged wraps a notifier so that every delivery is logged (pattern 3: a
// higher-order function from a thing to a thing of the same kind).
//
// It logs the outcome only, never the recipient or the message: the message
// contains a secret token, and an email address is personal data.
func Logged(n notify.Notifier, logger *slog.Logger) notify.Notifier {
	if logger == nil {
		logger = slog.Default()
	}
	return notify.NotifierFunc(func(to, msg string) error {
		start := time.Now()
		err := n.Notify(to, msg)
		if err != nil {
			logger.Error("notification failed", "error", err, "duration", time.Since(start))
			return err
		}
		logger.Info("notification sent", "duration", time.Since(start))
		return nil
	})
}
