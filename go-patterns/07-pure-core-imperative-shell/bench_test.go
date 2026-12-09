package invites_test

import (
	"fmt"
	"testing"
	"time"

	notify "github.com/yorhood/go-patterns/04-function-as-interface"
	invites "github.com/yorhood/go-patterns/07-pure-core-imperative-shell"
	"github.com/yorhood/go-patterns/07-pure-core-imperative-shell/core"
)

// Sinks prevent the compiler from optimizing the calls away.
var (
	sinkInvite core.Invite
	sinkEmails []string
)

// The core is a pure computation: it costs what the computation costs.

func BenchmarkCoreIssue(b *testing.B) {
	req := core.IssueRequest{Email: "ada@example.com", TTL: 72 * time.Hour}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sinkInvite, _ = core.Issue(req, t0, "tok").Get()
	}
}

func BenchmarkCoreRedeem(b *testing.B) {
	inv, _ := core.Issue(core.IssueRequest{Email: "ada@example.com", TTL: 72 * time.Hour}, t0, "tok").Get()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sinkInvite, _ = core.Redeem(inv, "bob", t0.Add(time.Hour))
	}
}

func BenchmarkCoreDueReminders(b *testing.B) {
	for _, n := range []int{1_000, 100_000} {
		all := make([]core.Invite, n)
		for i := range all {
			all[i] = core.Invite{
				Email:     "x@example.com",
				Token:     fmt.Sprint(i),
				IssuedAt:  t0,
				ExpiresAt: t0.Add(time.Duration(i%100) * time.Hour),
			}
		}
		b.Run(fmt.Sprintf("%d-invites", n), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				sinkEmails = core.DueReminders(all, t0, 24*time.Hour)
			}
		})
	}
}

// The whole shell (GATHER, DECIDE, ACT) with constant fakes: a fixed clock, a
// constant token and a no-op notifier, so that nothing grows between iterations
// and the benchmark measures the shell itself.
func BenchmarkShellInvite(b *testing.B) {
	svc, err := invites.NewService(invites.NewMemoryStore(),
		invites.WithClock(invites.ClockFunc(func() time.Time { return t0 })),
		invites.WithTokenSource(invites.TokenFunc(func() (string, error) { return "tok", nil })),
		invites.WithNotifier(notify.NotifierFunc(func(to, msg string) error { return nil })),
	)
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sinkInvite, _ = svc.Invite("ada@example.com")
	}
}
