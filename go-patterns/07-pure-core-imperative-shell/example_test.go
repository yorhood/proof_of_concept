package invites_test

import (
	"fmt"
	"time"
)

// GATHER, DECIDE, ACT. The shell reads the world, asks the pure core to
// decide, then performs the effects. Here the world is fake and fully
// deterministic, so the output is exact.
func Example() {
	w, svc := newWorld()

	inv, _ := svc.Invite("Ada@Example.com")
	fmt.Println(inv.Email, inv.Token, inv.ExpiresAt.Format(time.RFC3339))
	fmt.Println("email sent to:", w.sent[0].to)

	redeemed, _ := svc.Redeem(inv.Token, "ada")
	fmt.Println("redeemed by:", redeemed.RedeemedBy)

	// Output:
	// ada@example.com tok-1 2026-12-04T09:00:00Z
	// email sent to: ada@example.com
	// redeemed by: ada
}

// Time travel is one assignment: no sleep, no mocking framework.
func Example_timeTravel() {
	w, svc := newWorld()
	inv, _ := svc.Invite("ada@example.com")

	w.now = w.now.Add(73 * time.Hour) // three days later, instantly

	_, err := svc.Redeem(inv.Token, "ada")
	fmt.Println(err)

	// Output:
	// core: invite has expired
}

// Reminders: the shell loads everything, the core decides who is due.
func Example_reminders() {
	w, svc := newWorld()
	svc.Invite("early@example.com") // expires at t0+72h

	w.now = t0.Add(60 * time.Hour) // 12 hours left
	w.sent = nil

	n, _ := svc.SendReminders(24 * time.Hour)
	fmt.Println(n, "reminder to", w.sent[0].to)

	// Output:
	// 1 reminder to early@example.com
}
