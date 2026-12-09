// Command invites wires the REAL dependencies to the shell: the real clock,
// crypto/rand tokens, and a console notifier. This is the only place, with the
// shell, where the program touches the outside world.
//
//	go run ./07-pure-core-imperative-shell/cmd/invites
//
// The output contains a random token and the current time, so it differs on
// every run: that is exactly what the tests avoid by injecting fakes.
package main

import (
	"fmt"
	"log/slog"
	"os"
	"time"

	notify "github.com/yorhood/go-patterns/04-function-as-interface"
	invites "github.com/yorhood/go-patterns/07-pure-core-imperative-shell"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	svc, err := invites.NewService(invites.NewMemoryStore(),
		invites.WithTTL(48*time.Hour),
		invites.WithNotifier(invites.Logged(notify.ConsoleNotifier{W: os.Stdout}, logger)),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, "setup:", err)
		os.Exit(1)
	}

	inv, err := svc.Invite("ada@example.com")
	if err != nil {
		fmt.Fprintln(os.Stderr, "invite:", err)
		os.Exit(1)
	}
	fmt.Println("issued, expires at", inv.ExpiresAt.Format(time.RFC3339))

	redeemed, err := svc.Redeem(inv.Token, "ada")
	if err != nil {
		fmt.Fprintln(os.Stderr, "redeem:", err)
		os.Exit(1)
	}
	fmt.Println("redeemed by", redeemed.RedeemedBy)

	_, err = svc.Redeem(inv.Token, "eve")
	fmt.Println("second redeem:", err)
}
