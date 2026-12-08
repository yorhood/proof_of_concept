package notify_test

// The same test written twice, to compare the two styles side by side.

import (
	"testing"

	notify "github.com/yorhood/go-patterns/04-function-as-interface"
)

// mock is the classic hand-written test double.
type mock struct {
	calls []string
	err   error
}

func (m *mock) Notify(to, _ string) error {
	m.calls = append(m.calls, to)
	return m.err
}

func TestRegister_StructMock(t *testing.T) {
	m := &mock{}
	r := notify.NewRegistrar(m)

	if err := r.Register("a@example.com"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(m.calls) != 1 || m.calls[0] != "a@example.com" {
		t.Fatalf("calls = %v, want [a@example.com]", m.calls)
	}
}

func TestRegister_FuncAdapter(t *testing.T) {
	var got []string
	n := notify.NotifierFunc(
		func(to, _ string) error {
			got = append(got, to)
			return nil
		})
	r := notify.NewRegistrar(n)

	if err := r.Register("a@example.com"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0] != "a@example.com" {
		t.Fatalf("calls = %v, want [a@example.com]", got)
	}
}
