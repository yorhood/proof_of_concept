package core_test

// Note what is NOT in this file: no mock, no fake clock, no sleep, no I/O.
// The core takes the time and the token as arguments, so a test just passes them.

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/yorhood/go-patterns/07-pure-core-imperative-shell/core"
)

var t0 = time.Date(2026, time.December, 1, 9, 0, 0, 0, time.UTC)

func issue(t *testing.T, email string, ttl time.Duration, token string) core.Invite {
	t.Helper()
	inv, err := core.Issue(core.IssueRequest{Email: email, TTL: ttl}, t0, token).Get()
	if err != nil {
		t.Fatalf("Issue(%q) failed: %v", email, err)
	}
	return inv
}

func TestIssueBuildsAnInvite(t *testing.T) {
	inv := issue(t, "  Ada@Example.COM ", 72*time.Hour, "tok-1")

	want := core.Invite{
		Email:     "ada@example.com", // trimmed and lower-cased
		Token:     "tok-1",
		IssuedAt:  t0,
		ExpiresAt: t0.Add(72 * time.Hour),
	}
	if inv != want {
		t.Fatalf("got %+v\nwant %+v", inv, want)
	}
}

func TestIssueRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		req   core.IssueRequest
		token string
		want  error
	}{
		{"empty email", core.IssueRequest{Email: "", TTL: time.Hour}, "t", core.ErrInvalidEmail},
		{"no at sign", core.IssueRequest{Email: "ada.example.com", TTL: time.Hour}, "t", core.ErrInvalidEmail},
		{"no local part", core.IssueRequest{Email: "@example.com", TTL: time.Hour}, "t", core.ErrInvalidEmail},
		{"no domain", core.IssueRequest{Email: "ada@", TTL: time.Hour}, "t", core.ErrInvalidEmail},
		{"two at signs", core.IssueRequest{Email: "a@b@c", TTL: time.Hour}, "t", core.ErrInvalidEmail},
		{"space inside", core.IssueRequest{Email: "a da@example.com", TTL: time.Hour}, "t", core.ErrInvalidEmail},
		{"zero ttl", core.IssueRequest{Email: "ada@example.com", TTL: 0}, "t", core.ErrInvalidTTL},
		{"negative ttl", core.IssueRequest{Email: "ada@example.com", TTL: -time.Hour}, "t", core.ErrInvalidTTL},
		{"empty token", core.IssueRequest{Email: "ada@example.com", TTL: time.Hour}, "", core.ErrEmptyToken},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := core.Issue(tt.req, t0, tt.token).Get()
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

// Purity: same inputs, same output, every time.
func TestIssueIsDeterministic(t *testing.T) {
	req := core.IssueRequest{Email: "ada@example.com", TTL: time.Hour}

	first, _ := core.Issue(req, t0, "tok").Get()
	for i := 0; i < 100; i++ {
		again, _ := core.Issue(req, t0, "tok").Get()
		if again != first {
			t.Fatalf("run %d: got %+v, want %+v", i, again, first)
		}
	}
}

func TestRedeemReturnsANewInviteAndLeavesTheOriginalUntouched(t *testing.T) {
	original := issue(t, "ada@example.com", 72*time.Hour, "tok")
	snapshot := original

	redeemed, err := core.Redeem(original, "bob", t0.Add(time.Hour))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if original != snapshot {
		t.Fatalf("the original invite was modified: %+v", original)
	}
	if !redeemed.Redeemed() || redeemed.RedeemedBy != "bob" || !redeemed.RedeemedAt.Equal(t0.Add(time.Hour)) {
		t.Fatalf("redeemed = %+v, want it redeemed by bob at t0+1h", redeemed)
	}
}

// Time travel is just another argument: no sleep, no clock to fake.
func TestRedeemExpiryBoundary(t *testing.T) {
	inv := issue(t, "ada@example.com", 72*time.Hour, "tok")

	tests := []struct {
		name string
		now  time.Time
		want error
	}{
		{"right after issue", t0, nil},
		{"one nanosecond before expiry", inv.ExpiresAt.Add(-time.Nanosecond), nil},
		{"exactly at expiry", inv.ExpiresAt, core.ErrExpired},
		{"73 hours later", t0.Add(73 * time.Hour), core.ErrExpired},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := core.Redeem(inv, "bob", tt.now)
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestRedeemTwiceFails(t *testing.T) {
	inv := issue(t, "ada@example.com", 72*time.Hour, "tok")

	once, err := core.Redeem(inv, "bob", t0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := core.Redeem(once, "eve", t0); !errors.Is(err, core.ErrAlreadyRedeemed) {
		t.Fatalf("err = %v, want ErrAlreadyRedeemed", err)
	}
}

func TestDueReminders(t *testing.T) {
	mk := func(email string, ttl time.Duration) core.Invite {
		return issue(t, email, ttl, "tok-"+email)
	}

	redeemed, err := core.Redeem(mk("redeemed@x.io", 2*time.Hour), "bob", t0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	invites := []core.Invite{
		mk("soon@x.io", 6*time.Hour),        // due: expires within 24h
		mk("later@x.io", 100*time.Hour),     // not due: too far
		redeemed,                            // not due: already used
		mk("edge@x.io", 24*time.Hour),       // due: exactly at the window edge
		mk("expired@x.io", time.Nanosecond), // not due: already expired at "now" below
	}
	now := t0.Add(time.Minute)

	got := core.DueReminders(invites, now, 24*time.Hour)
	want := []string{"soon@x.io", "edge@x.io"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestDueRemindersOfNothingIsAnEmptySlice(t *testing.T) {
	got := core.DueReminders(nil, t0, time.Hour)
	if got == nil || len(got) != 0 {
		t.Fatalf("got %#v, want an empty, non-nil slice", got)
	}
}
