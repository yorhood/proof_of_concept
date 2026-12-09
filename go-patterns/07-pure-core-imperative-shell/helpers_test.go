package invites_test

// A fake world for the shell tests: a clock you can move, deterministic tokens
// and a notifier that records messages. All three are plain closures: this is
// pattern 4 (Function-as-Interface) doing its job, with no mock struct.

import (
	"fmt"
	"time"

	notify "github.com/yorhood/go-patterns/04-function-as-interface"
	invites "github.com/yorhood/go-patterns/07-pure-core-imperative-shell"
)

type message struct{ to, msg string }

type world struct {
	now   time.Time // move it to travel in time: no sleep needed
	n     int
	sent  []message
	store *invites.MemoryStore
}

var t0 = time.Date(2026, time.December, 1, 9, 0, 0, 0, time.UTC)

// newWorld returns a fake world and a Service wired to it. Extra options are
// applied last, so they can override the fakes.
func newWorld(opts ...invites.Option) (*world, *invites.Service) {
	w := &world{now: t0, store: invites.NewMemoryStore()}

	base := []invites.Option{
		invites.WithClock(invites.ClockFunc(func() time.Time { return w.now })),
		invites.WithTokenSource(invites.TokenFunc(func() (string, error) {
			w.n++
			return fmt.Sprintf("tok-%d", w.n), nil
		})),
		invites.WithNotifier(notify.NotifierFunc(func(to, msg string) error {
			w.sent = append(w.sent, message{to, msg})
			return nil
		})),
	}

	svc, err := invites.NewService(w.store, append(base, opts...)...)
	if err != nil {
		panic(err)
	}
	return w, svc
}
