package invites_test

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	notify "github.com/yorhood/go-patterns/04-function-as-interface"
	invites "github.com/yorhood/go-patterns/07-pure-core-imperative-shell"
	"github.com/yorhood/go-patterns/07-pure-core-imperative-shell/core"
)

var errBoom = errors.New("boom")

func TestInviteSavesAndNotifies(t *testing.T) {
	w, svc := newWorld()

	inv, err := svc.Invite("  Ada@Example.com ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if inv.Email != "ada@example.com" || inv.Token != "tok-1" {
		t.Fatalf("invite = %+v, want ada@example.com / tok-1", inv)
	}
	if want := t0.Add(invites.DefaultTTL); !inv.ExpiresAt.Equal(want) {
		t.Fatalf("ExpiresAt = %s, want %s", inv.ExpiresAt, want)
	}
	if saved, err := w.store.Get("tok-1"); err != nil || saved != inv {
		t.Fatalf("store has (%+v, %v), want the issued invite", saved, err)
	}
	if len(w.sent) != 1 || w.sent[0].to != "ada@example.com" || !strings.Contains(w.sent[0].msg, "tok-1") {
		t.Fatalf("sent = %+v, want one message to ada@example.com containing the token", w.sent)
	}
}

func TestInviteWithCustomTTL(t *testing.T) {
	_, svc := newWorld(invites.WithTTL(time.Hour))

	inv, err := svc.Invite("ada@example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := t0.Add(time.Hour); !inv.ExpiresAt.Equal(want) {
		t.Fatalf("ExpiresAt = %s, want %s", inv.ExpiresAt, want)
	}
}

func TestInviteWithAnInvalidEmailHasNoSideEffect(t *testing.T) {
	w, svc := newWorld()

	_, err := svc.Invite("not-an-email")
	if !errors.Is(err, core.ErrInvalidEmail) {
		t.Fatalf("err = %v, want ErrInvalidEmail", err)
	}

	all, _ := w.store.All()
	if len(all) != 0 || len(w.sent) != 0 {
		t.Fatalf("%d saved, %d sent; want nothing for an invalid request", len(all), len(w.sent))
	}
}

func TestInviteWhenTheTokenSourceFails(t *testing.T) {
	w, svc := newWorld(invites.WithTokenSource(invites.TokenFunc(func() (string, error) {
		return "", errBoom
	})))

	_, err := svc.Invite("ada@example.com")
	if !errors.Is(err, errBoom) {
		t.Fatalf("err = %v, want it to wrap errBoom", err)
	}
	if all, _ := w.store.All(); len(all) != 0 || len(w.sent) != 0 {
		t.Fatalf("%d saved, %d sent; want nothing", len(all), len(w.sent))
	}
}

// Documented behavior: the invite is kept, and the error says it was not delivered.
func TestInviteWhenTheNotifierFailsKeepsTheInvite(t *testing.T) {
	w, svc := newWorld(invites.WithNotifier(notify.NotifierFunc(func(to, msg string) error {
		return errBoom
	})))

	inv, err := svc.Invite("ada@example.com")
	if !errors.Is(err, errBoom) {
		t.Fatalf("err = %v, want it to wrap errBoom", err)
	}
	if inv.Token == "" {
		t.Fatal("the saved invite must be returned so the caller can resend it")
	}
	if _, err := w.store.Get(inv.Token); err != nil {
		t.Fatalf("the invite must be saved: %v", err)
	}
}

func TestRedeem(t *testing.T) {
	w, svc := newWorld()
	inv, _ := svc.Invite("ada@example.com")

	w.now = t0.Add(time.Hour)
	redeemed, err := svc.Redeem(inv.Token, "ada")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if redeemed.RedeemedBy != "ada" || !redeemed.RedeemedAt.Equal(t0.Add(time.Hour)) {
		t.Fatalf("redeemed = %+v, want by ada at t0+1h", redeemed)
	}
	if saved, _ := w.store.Get(inv.Token); saved != redeemed {
		t.Fatalf("the store was not updated: %+v", saved)
	}
}

// Time travel is a field assignment. A 73-hour wait takes no time at all.
func TestRedeemAfterTheTTLByMovingTheClock(t *testing.T) {
	w, svc := newWorld()
	inv, _ := svc.Invite("ada@example.com")

	w.now = t0.Add(73 * time.Hour)

	if _, err := svc.Redeem(inv.Token, "ada"); !errors.Is(err, core.ErrExpired) {
		t.Fatalf("err = %v, want ErrExpired", err)
	}
}

func TestRedeemTwice(t *testing.T) {
	_, svc := newWorld()
	inv, _ := svc.Invite("ada@example.com")

	if _, err := svc.Redeem(inv.Token, "ada"); err != nil {
		t.Fatalf("first redeem failed: %v", err)
	}
	if _, err := svc.Redeem(inv.Token, "eve"); !errors.Is(err, core.ErrAlreadyRedeemed) {
		t.Fatalf("err = %v, want ErrAlreadyRedeemed", err)
	}
}

func TestRedeemUnknownToken(t *testing.T) {
	_, svc := newWorld()

	if _, err := svc.Redeem("nope", "ada"); !errors.Is(err, invites.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

// Atomicity is the shell's job: the core is pure and cannot prevent this.
func TestConcurrentRedeemsSucceedExactlyOnce(t *testing.T) {
	_, svc := newWorld()
	inv, _ := svc.Invite("ada@example.com")

	const attempts = 50
	var wg sync.WaitGroup
	var mu sync.Mutex
	successes, alreadyRedeemed := 0, 0

	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := svc.Redeem(inv.Token, "someone")

			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				successes++
			case errors.Is(err, core.ErrAlreadyRedeemed):
				alreadyRedeemed++
			default:
				t.Errorf("unexpected error: %v", err)
			}
		}()
	}
	wg.Wait()

	if successes != 1 || alreadyRedeemed != attempts-1 {
		t.Fatalf("%d successes, %d already-redeemed; want 1 and %d", successes, alreadyRedeemed, attempts-1)
	}
}

func TestSendReminders(t *testing.T) {
	w, svc := newWorld()

	mustInvite := func(email string) core.Invite {
		t.Helper()
		inv, err := svc.Invite(email)
		if err != nil {
			t.Fatalf("Invite(%s): %v", email, err)
		}
		return inv
	}

	mustInvite("a@example.com") // issued at t0, expires at t0+72h

	w.now = t0.Add(48 * time.Hour)
	mustInvite("b@example.com") // expires at t0+120h
	c := mustInvite("c@example.com")
	if _, err := svc.Redeem(c.Token, "c"); err != nil { // already used: no reminder
		t.Fatalf("Redeem: %v", err)
	}

	w.sent = nil                   // forget the invitation emails
	w.now = t0.Add(60 * time.Hour) // a has 12h left, b has 60h left

	n, err := svc.SendReminders(24 * time.Hour)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != 1 || len(w.sent) != 1 || w.sent[0].to != "a@example.com" {
		t.Fatalf("sent %d reminders %+v, want one to a@example.com", n, w.sent)
	}
}

func TestSendRemindersStopsAtTheFirstNotifierError(t *testing.T) {
	reminding, reminders := false, 0

	_, svc := newWorld(invites.WithNotifier(notify.NotifierFunc(func(to, msg string) error {
		if !reminding {
			return nil // invitation emails go through
		}
		reminders++
		if reminders == 2 {
			return errBoom
		}
		return nil
	})))

	for _, email := range []string{"a@example.com", "b@example.com", "c@example.com"} {
		if _, err := svc.Invite(email); err != nil {
			t.Fatalf("Invite(%s): %v", email, err)
		}
	}

	reminding = true
	n, err := svc.SendReminders(100 * time.Hour)

	if !errors.Is(err, errBoom) {
		t.Fatalf("err = %v, want it to wrap errBoom", err)
	}
	if n != 1 {
		t.Fatalf("sent = %d, want 1 (the one before the failure)", n)
	}
	if reminders != 2 {
		t.Fatalf("notifier called %d times, want 2: it must stop at the first error", reminders)
	}
}

func TestNewServiceValidatesItsInputs(t *testing.T) {
	store := invites.NewMemoryStore()

	tests := []struct {
		name  string
		store invites.Store
		opts  []invites.Option
	}{
		{"nil store", nil, nil},
		{"zero ttl", store, []invites.Option{invites.WithTTL(0)}},
		{"negative ttl", store, []invites.Option{invites.WithTTL(-time.Hour)}},
		{"nil clock", store, []invites.Option{invites.WithClock(nil)}},
		{"nil token source", store, []invites.Option{invites.WithTokenSource(nil)}},
		{"nil notifier", store, []invites.Option{invites.WithNotifier(nil)}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, err := invites.NewService(tt.store, tt.opts...)
			if err == nil || svc != nil {
				t.Fatalf("got (%v, %v), want an error and no service", svc, err)
			}
		})
	}
}

// The defaults are the real dependencies: the real clock and real randomness.
// Assertions are bounds and shapes, never exact values.
func TestDefaultsUseTheRealClockAndRandomTokens(t *testing.T) {
	svc, err := invites.NewService(invites.NewMemoryStore())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	before := time.Now()
	a, errA := svc.Invite("a@example.com")
	b, errB := svc.Invite("b@example.com")
	after := time.Now()

	if errA != nil || errB != nil {
		t.Fatalf("unexpected errors: %v, %v", errA, errB)
	}
	if a.IssuedAt.Before(before) || a.IssuedAt.After(after) {
		t.Fatalf("IssuedAt = %s, want it between %s and %s", a.IssuedAt, before, after)
	}
	if len(a.Token) != 32 || a.Token == b.Token {
		t.Fatalf("tokens = %q, %q; want two distinct 32-char tokens", a.Token, b.Token)
	}
}

func testLogger(buf *bytes.Buffer) *slog.Logger {
	return slog.New(slog.NewTextHandler(buf, &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) == 0 && (a.Key == slog.TimeKey || a.Key == "duration") {
				return slog.Attr{}
			}
			return a
		},
	}))
}

// Logged is a higher-order wrapper (pattern 3). It must never leak the
// recipient or the message: the message holds a secret, the address is personal data.
func TestLoggedNotifierLogsTheOutcomeButNeverTheContent(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		var buf bytes.Buffer
		inner := notify.NotifierFunc(func(to, msg string) error { return nil })

		err := invites.Logged(inner, testLogger(&buf)).Notify("ada@example.com", "secret-token-123")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		out := buf.String()
		if !strings.Contains(out, "notification sent") {
			t.Fatalf("log = %q, want a success line", out)
		}
		if strings.Contains(out, "ada@example.com") || strings.Contains(out, "secret-token-123") {
			t.Fatalf("log = %q leaks the recipient or the token", out)
		}
	})

	t.Run("failure", func(t *testing.T) {
		var buf bytes.Buffer
		inner := notify.NotifierFunc(func(to, msg string) error { return errBoom })

		err := invites.Logged(inner, testLogger(&buf)).Notify("ada@example.com", "secret-token-123")
		if !errors.Is(err, errBoom) {
			t.Fatalf("err = %v, want errBoom: Logged must not swallow errors", err)
		}
		if !strings.Contains(buf.String(), "notification failed") {
			t.Fatalf("log = %q, want a failure line", buf.String())
		}
	})
}

func TestMemoryStoreAllIsOrderedAndIsACopy(t *testing.T) {
	store := invites.NewMemoryStore()
	at := func(h int) time.Time { return t0.Add(time.Duration(h) * time.Hour) }

	// Inserted in a scrambled order, with a tie on IssuedAt.
	for _, inv := range []core.Invite{
		{Token: "c", IssuedAt: at(2)},
		{Token: "b", IssuedAt: at(1)},
		{Token: "a", IssuedAt: at(1)},
	} {
		store.Save(inv)
	}

	all, _ := store.All()
	got := all[0].Token + all[1].Token + all[2].Token
	if got != "abc" {
		t.Fatalf("order = %q, want abc (by IssuedAt, then token)", got)
	}

	all[0].Email = "hacked@example.com"
	again, _ := store.All()
	if again[0].Email != "" {
		t.Fatal("modifying the result of All changed the store")
	}
}

func TestMemoryStoreIsSafeForConcurrentUse(t *testing.T) {
	store := invites.NewMemoryStore()
	var wg sync.WaitGroup

	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				token := string(rune('a' + i))
				store.Save(core.Invite{Token: token})
				store.Get(token)
				store.All()
			}
		}()
	}
	wg.Wait()

	if all, _ := store.All(); len(all) != 8 {
		t.Fatalf("len = %d, want 8", len(all))
	}
}
