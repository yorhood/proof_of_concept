// Package core is the PURE CORE of the invitations feature.
//
// Every function here is a deterministic computation: the same inputs always
// give the same output. The core never asks for the time, never generates
// randomness and never does I/O. Whatever it needs (the current time, a token)
// is passed in as a plain VALUE by the imperative shell.
//
// That is what makes it trivial to test (no mock, no clock, no sleep) and easy
// to reason about. It is also enforced: see arch_test.go in the parent package,
// which fails if this package imports os, net, math/rand... or calls time.Now.
//
// It composes the earlier patterns of the series: Issue is a Result[T]
// pipeline (pattern 1), Redeem returns a NEW Invite instead of mutating
// (pattern 6), and DueReminders is a single-pass FilterMap (pattern 5).
package core

import (
	"errors"
	"strings"
	"time"

	result "github.com/yorhood/go-patterns/01-result"
	slicefn "github.com/yorhood/go-patterns/05-generic-map-filter"
)

var (
	ErrInvalidEmail    = errors.New("core: invalid email address")
	ErrInvalidTTL      = errors.New("core: ttl must be positive")
	ErrEmptyToken      = errors.New("core: token must not be empty")
	ErrExpired         = errors.New("core: invite has expired")
	ErrAlreadyRedeemed = errors.New("core: invite already redeemed")
)

// Invite is an immutable value: no function changes one, they return a new one.
// All its fields are plain values, so copying it is cheap and fully safe.
type Invite struct {
	Email      string
	Token      string
	IssuedAt   time.Time
	ExpiresAt  time.Time
	RedeemedBy string    // empty until redeemed
	RedeemedAt time.Time // zero until redeemed
}

// Redeemed reports whether the invite has been used.
func (i Invite) Redeemed() bool { return i.RedeemedBy != "" }

// Expired reports whether the invite is expired at the instant now.
// An invite expires AT ExpiresAt: it is no longer valid at that exact instant.
func (i Invite) Expired(now time.Time) bool { return !now.Before(i.ExpiresAt) }

// IssueRequest is what the caller asks for.
type IssueRequest struct {
	Email string
	TTL   time.Duration
}

// Issue validates req and builds an Invite.
//
// now and token are parameters: the core neither reads a clock nor generates
// randomness. It is a Result[T] pipeline, so the first failing step wins.
func Issue(req IssueRequest, now time.Time, token string) result.Result[Invite] {
	r := result.Ok(req)
	r = result.AndThen(r, normalizeEmail)
	r = result.AndThen(r, checkTTL)
	r = result.AndThen(r, func(q IssueRequest) (IssueRequest, error) {
		if token == "" {
			return q, ErrEmptyToken
		}
		return q, nil
	})
	return result.Map(r, func(q IssueRequest) Invite {
		return Invite{
			Email:     q.Email,
			Token:     token,
			IssuedAt:  now,
			ExpiresAt: now.Add(q.TTL),
		}
	})
}

func normalizeEmail(q IssueRequest) (IssueRequest, error) {
	email := strings.ToLower(strings.TrimSpace(q.Email))
	local, domain, ok := strings.Cut(email, "@")
	if !ok || local == "" || domain == "" || strings.ContainsAny(email, " \t\r\n") || strings.Contains(domain, "@") {
		return q, ErrInvalidEmail
	}
	q.Email = email // q is a copy: the caller's request is untouched
	return q, nil
}

func checkTTL(q IssueRequest) (IssueRequest, error) {
	if q.TTL <= 0 {
		return q, ErrInvalidTTL
	}
	return q, nil
}

// Redeem returns a NEW Invite marked as redeemed by `by` at now.
// inv itself is never modified.
func Redeem(inv Invite, by string, now time.Time) (Invite, error) {
	switch {
	case inv.Redeemed():
		return Invite{}, ErrAlreadyRedeemed
	case inv.Expired(now):
		return Invite{}, ErrExpired
	}
	inv.RedeemedBy = by // inv is a copy: the caller's invite is untouched
	inv.RedeemedAt = now
	return inv, nil
}

// DueReminders returns the emails of the invites that are still pending
// (neither redeemed nor expired at now) and expire within `within`.
// The order of invites is preserved. It filters and maps in ONE pass.
func DueReminders(invites []Invite, now time.Time, within time.Duration) []string {
	return slicefn.FilterMap(invites, func(i Invite) (string, bool) {
		due := !i.Redeemed() && !i.Expired(now) && i.ExpiresAt.Sub(now) <= within
		return i.Email, due
	})
}
