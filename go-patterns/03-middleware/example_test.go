package middleware_test

import (
	"bytes"
	"fmt"
	"net/http"

	middleware "github.com/yorhood/go-patterns/03-middleware"
)

// The handler only does its job. Logging, panic recovery and auth are layers
// declared once, in one place, in a deliberate order.
func Example() {
	var buf bytes.Buffer
	logger := newLogger(&buf)

	mux := http.NewServeMux()
	mux.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "hello")
	})

	h := middleware.Chain(mux,
		middleware.Logging(logger),        // outermost: sees the final status
		middleware.Recover(logger),        // turns panics into 500
		middleware.RequireToken("s3cret"), // closest to the handler
	)

	rec := do(h, http.MethodGet, "/hello", "Bearer s3cret")
	fmt.Println(rec.Code, rec.Body.String())
	fmt.Print(buf.String())

	// Output:
	// 200 hello
	// level=INFO msg=request method=GET path=/hello status=200
}

// Order is behavior. The same two middlewares, swapped: a rejected request
// either shows up in the logs, or silently disappears.
func Example_order() {
	auth := middleware.RequireToken("s3cret")

	var loggingFirst, authFirst bytes.Buffer

	do(middleware.Chain(okHandler, middleware.Logging(newLogger(&loggingFirst)), auth),
		http.MethodGet, "/private", "")
	do(middleware.Chain(okHandler, auth, middleware.Logging(newLogger(&authFirst))),
		http.MethodGet, "/private", "")

	fmt.Print("Logging, Auth: ", loggingFirst.String())
	fmt.Println("Auth, Logging:", authFirst.Len() == 0, "(nothing logged)")

	// Output:
	// Logging, Auth: level=INFO msg=request method=GET path=/private status=401
	// Auth, Logging: true (nothing logged)
}

// A panic becomes a 500, and the outer Logging layer still reports it.
func Example_panic() {
	var buf bytes.Buffer
	logger := newLogger(&buf)

	boom := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	})

	h := middleware.Chain(boom, middleware.Logging(logger), middleware.Recover(logger))
	rec := do(h, http.MethodGet, "/boom", "")

	fmt.Println(rec.Code)
	fmt.Print(buf.String())

	// Output:
	// 500
	// level=ERROR msg="panic recovered" method=GET path=/boom panic=boom
	// level=INFO msg=request method=GET path=/boom status=500
}
