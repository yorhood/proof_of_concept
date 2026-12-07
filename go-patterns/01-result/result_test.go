package result_test

import (
	"errors"
	"fmt"
	"strconv"
	"testing"

	result "github.com/yorhood/go-patterns/01-result"
)

func TestOf(t *testing.T) {
	boom := errors.New("boom")

	tests := []struct {
		name    string
		val     int
		err     error
		wantOk  bool
		wantVal int
	}{
		{"success", 42, nil, true, 42},
		{"failure", 0, boom, false, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := result.Of(tt.val, tt.err)
			if r.IsOk() != tt.wantOk {
				t.Fatalf("IsOk() = %v, want %v", r.IsOk(), tt.wantOk)
			}
			v, err := r.Get()
			if v != tt.wantVal || !errors.Is(err, tt.err) {
				t.Fatalf("Get() = (%v, %v), want (%v, %v)", v, err, tt.wantVal, tt.err)
			}
		})
	}
}

func TestErrWithNilErrorNeverSucceeds(t *testing.T) {
	r := result.Err[int](nil)
	if r.IsOk() {
		t.Fatal("Err(nil) must not produce a successful Result")
	}
	if _, err := r.Get(); !errors.Is(err, result.ErrNilError) {
		t.Fatalf("err = %v, want ErrNilError", err)
	}
}

func TestZeroValueIsOk(t *testing.T) {
	var r result.Result[string]
	if !r.IsOk() {
		t.Fatal("zero value should be Ok")
	}
	if v, err := r.Get(); v != "" || err != nil {
		t.Fatalf("Get() = (%q, %v), want (\"\", nil)", v, err)
	}
}

func TestOrElse(t *testing.T) {
	if got := result.Ok(7).OrElse(-1); got != 7 {
		t.Fatalf("Ok.OrElse = %d, want 7", got)
	}
	if got := result.Err[int](errors.New("x")).OrElse(-1); got != -1 {
		t.Fatalf("Err.OrElse = %d, want -1", got)
	}
}

func TestAndThenShortCircuits(t *testing.T) {
	boom := errors.New("boom")
	calls := 0
	next := func(n int) (int, error) {
		calls++
		return n + 1, nil
	}

	r := result.Err[int](boom)
	r = result.AndThen(r, next)
	r = result.AndThen(r, next)

	if calls != 0 {
		t.Fatalf("steps after an error must not run, got %d calls", calls)
	}
	if _, err := r.Get(); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want boom", err)
	}
}

func TestMapShortCircuits(t *testing.T) {
	boom := errors.New("boom")
	called := false

	r := result.Map(result.Err[int](boom), func(n int) string {
		called = true
		return strconv.Itoa(n)
	})

	if called {
		t.Fatal("Map must not call f on an error")
	}
	if _, err := r.Get(); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want boom", err)
	}
}

func TestAndThenChangesType(t *testing.T) {
	r := result.AndThen(result.Ok("12"), strconv.Atoi)
	r2 := result.Map(r, func(n int) string { return fmt.Sprint(n * 2) })

	got, err := r2.Get()
	if err != nil || got != "24" {
		t.Fatalf("Get() = (%q, %v), want (\"24\", nil)", got, err)
	}
}

func TestErrorIdentityIsPreservedThroughThePipeline(t *testing.T) {
	_, err := processResult("500").Get()
	if !errors.Is(err, ErrOutOfRange) {
		t.Fatalf("err = %v, want ErrOutOfRange", err)
	}

	_, err = processResult("80").Get()
	if !errors.Is(err, ErrOutOfStock) {
		t.Fatalf("err = %v, want ErrOutOfStock", err)
	}

	_, err = processResult("abc").Get()
	var numErr *strconv.NumError
	if !errors.As(err, &numErr) {
		t.Fatalf("err = %v, want *strconv.NumError", err)
	}
}

// The Result pipeline must behave exactly like the classic one.
func TestPipelineMatchesClassicVersion(t *testing.T) {
	inputs := []string{"1", "3", "50", "51", "100", "101", "0", "-4", "abc", ""}

	for _, in := range inputs {
		t.Run("input="+in, func(t *testing.T) {
			wantRcpt, wantErr := processClassic(in)
			gotRcpt, gotErr := processResult(in).Get()

			if gotRcpt != wantRcpt {
				t.Fatalf("receipt = %+v, want %+v", gotRcpt, wantRcpt)
			}
			if (gotErr == nil) != (wantErr == nil) ||
				(gotErr != nil && gotErr.Error() != wantErr.Error()) {
				t.Fatalf("err = %v, want %v", gotErr, wantErr)
			}
		})
	}
}
