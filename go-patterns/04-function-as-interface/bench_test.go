package notify_test

import (
	"testing"

	notify "github.com/yorhood/go-patterns/04-function-as-interface"
)

// Sink prevents the compiler from optimizing the calls away.
var sink error

type nopNotifier struct{}

func (nopNotifier) Notify(to, msg string) error { return nil }

// Both are called through the interface, which is how a consumer sees them.
func BenchmarkStructThroughInterface(b *testing.B) {
	var n notify.Notifier = nopNotifier{}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sink = n.Notify("a@example.com", "hi")
	}
}

func BenchmarkFuncAdapterThroughInterface(b *testing.B) {
	var n notify.Notifier = notify.NotifierFunc(func(to, msg string) error { return nil })
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sink = n.Notify("a@example.com", "hi")
	}
}

// A closure that captures state, as a test double typically does.
func BenchmarkFuncAdapterCapturingState(b *testing.B) {
	count := 0
	var n notify.Notifier = notify.NotifierFunc(func(to, msg string) error {
		count++
		return nil
	})
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sink = n.Notify("a@example.com", "hi")
	}
	_ = count
}

func BenchmarkMultiOfThree(b *testing.B) {
	nop := notify.NotifierFunc(func(to, msg string) error { return nil })
	n := notify.Multi(nop, nop, nop)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sink = n.Notify("a@example.com", "hi")
	}
}
