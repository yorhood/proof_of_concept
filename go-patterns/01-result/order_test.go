package result_test

// A tiny order domain shared by the tests, the examples and the benchmarks.
// It has three fallible steps (parse, validate, reserve) and one pure step.

import (
	"errors"
	"strconv"

	result "github.com/yorhood/go-patterns/01-result"
)

const (
	maxQty         = 100
	stock          = 50
	unitPriceCents = 1999
)

var (
	ErrOutOfRange = errors.New("quantity must be between 1 and 100")
	ErrOutOfStock = errors.New("not enough stock")
)

type Receipt struct {
	Qty        int
	TotalCents int
}

func validate(q int) (int, error) {
	if q < 1 || q > maxQty {
		return 0, ErrOutOfRange
	}
	return q, nil
}

func reserve(q int) (int, error) {
	if q > stock {
		return 0, ErrOutOfStock
	}
	return q, nil
}

func toReceipt(q int) Receipt {
	return Receipt{Qty: q, TotalCents: q * unitPriceCents}
}

// processClassic is the idiomatic version: (T, error) and explicit checks.
func processClassic(raw string) (Receipt, error) {
	qty, err := strconv.Atoi(raw)
	if err != nil {
		return Receipt{}, err
	}
	qty, err = validate(qty)
	if err != nil {
		return Receipt{}, err
	}
	qty, err = reserve(qty)
	if err != nil {
		return Receipt{}, err
	}
	return toReceipt(qty), nil
}

// processResult is the same pipeline written with Result[T].
func processResult(raw string) result.Result[Receipt] {
	n := result.Of(strconv.Atoi(raw))
	n = result.AndThen(n, validate)
	n = result.AndThen(n, reserve)
	return result.Map(n, toReceipt)
}
