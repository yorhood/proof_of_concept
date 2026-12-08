package slicefn_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"testing"

	slicefn "github.com/yorhood/go-patterns/05-generic-map-filter"
)

func isEven(n int) bool { return n%2 == 0 }

func TestMap(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []string
	}{
		{"several", []int{1, 2, 3}, []string{"1", "2", "3"}},
		{"single", []int{42}, []string{"42"}},
		{"empty", []int{}, []string{}},
		{"nil input", nil, []string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// strconv.Itoa is passed as is: T and U are inferred (int -> string).
			got := slicefn.Map(tt.in, strconv.Itoa)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestFilter(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{"some", []int{1, 2, 3, 4, 5, 6}, []int{2, 4, 6}},
		{"all", []int{2, 4}, []int{2, 4}},
		{"none", []int{1, 3}, []int{}},
		{"empty", []int{}, []int{}},
		{"nil input", nil, []int{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := slicefn.Filter(tt.in, isEven)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestFilterMap(t *testing.T) {
	parseEven := func(s string) (int, bool) {
		n, err := strconv.Atoi(s)
		return n, err == nil && isEven(n)
	}

	got := slicefn.FilterMap([]string{"2", "x", "3", "8", ""}, parseEven)
	want := []int{2, 8}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}

	if got := slicefn.FilterMap([]string{"x"}, parseEven); got == nil || len(got) != 0 {
		t.Fatalf("got %#v, want an empty, non-nil slice", got)
	}
}

// FilterMap must be equivalent to Filter then Map.
func TestFilterMapMatchesFilterThenMap(t *testing.T) {
	in := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	square := func(n int) int { return n * n }

	chained := slicefn.Map(slicefn.Filter(in, isEven), square)
	fused := slicefn.FilterMap(in, func(n int) (int, bool) { return n * n, isEven(n) })

	if !reflect.DeepEqual(chained, fused) {
		t.Fatalf("chained %v != fused %v", chained, fused)
	}
}

func TestMapErrSuccess(t *testing.T) {
	got, err := slicefn.MapErr([]string{"1", "2", "3"}, strconv.Atoi)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := []int{1, 2, 3}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestMapErrStopsAtTheFirstError(t *testing.T) {
	calls := 0
	boom := errors.New("boom")

	got, err := slicefn.MapErr([]int{1, 2, 3, 4}, func(n int) (int, error) {
		calls++
		if n == 2 {
			return 0, boom
		}
		return n, nil
	})

	if got != nil {
		t.Fatalf("result = %v, want nil on error", got)
	}
	if calls != 2 {
		t.Fatalf("f called %d times, want 2 (it must stop at the first error)", calls)
	}
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want it to wrap boom", err)
	}
	if !strings.Contains(err.Error(), "element 1") {
		t.Fatalf("err = %q, want it to name the failing index (1)", err)
	}
}

func TestFunctionsAreCalledOncePerElementInOrder(t *testing.T) {
	in := []int{3, 1, 2}

	var seen []int
	record := func(n int) int { seen = append(seen, n); return n }

	slicefn.Map(in, record)
	if !reflect.DeepEqual(seen, in) {
		t.Fatalf("Map visited %v, want %v", seen, in)
	}

	seen = nil
	slicefn.Filter(in, func(n int) bool { record(n); return true })
	if !reflect.DeepEqual(seen, in) {
		t.Fatalf("Filter visited %v, want %v", seen, in)
	}

	seen = nil
	slicefn.FilterMap(in, func(n int) (int, bool) { return record(n), true })
	if !reflect.DeepEqual(seen, in) {
		t.Fatalf("FilterMap visited %v, want %v", seen, in)
	}
}

func TestInputIsNeverModified(t *testing.T) {
	in := []int{1, 2, 3, 4}
	snapshot := append([]int(nil), in...)

	slicefn.Map(in, func(n int) int { return n * 10 })
	slicefn.Filter(in, isEven)
	slicefn.FilterMap(in, func(n int) (int, bool) { return n, true })

	if !reflect.DeepEqual(in, snapshot) {
		t.Fatalf("input changed: %v, was %v", in, snapshot)
	}
}

// The result owns its memory: writing to it never touches the input.
func TestResultDoesNotAliasTheInput(t *testing.T) {
	in := []int{2, 4, 6}

	out := slicefn.Filter(in, isEven)
	out[0] = 99

	if in[0] != 2 {
		t.Fatalf("writing to the result changed the input: %v", in)
	}
}

// Elements are copied, not cloned: pointers still point to the same values.
func TestPointerElementsStayShared(t *testing.T) {
	type user struct{ active bool }
	a, b := &user{active: true}, &user{active: false}

	got := slicefn.Filter([]*user{a, b}, func(u *user) bool { return u.active })

	if len(got) != 1 || got[0] != a {
		t.Fatalf("got %v, want the same pointer as the input", got)
	}
}

// Why results are never nil: an empty result is "[]" in JSON, not "null".
func TestEmptyResultsMarshalToAnEmptyJSONArray(t *testing.T) {
	filtered := slicefn.Filter([]int{1, 3}, isEven)

	b, err := json.Marshal(filtered)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(b) != "[]" {
		t.Fatalf("json = %s, want []", b)
	}
}
