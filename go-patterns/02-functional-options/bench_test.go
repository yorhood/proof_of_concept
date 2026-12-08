package server_test

import (
	"testing"
	"time"

	server "github.com/yorhood/go-patterns/02-functional-options"
)

// Sink prevents the compiler from optimizing the calls away.
var sink *server.Server

func BenchmarkNewNoOptions(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sink, _ = server.New(":8080")
	}
}

func BenchmarkNewThreeOptions(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sink, _ = server.New(":8080",
			server.WithTimeout(5*time.Second),
			server.WithMaxConns(50),
			server.WithMaxConns(60),
		)
	}
}

// BenchmarkPresetReuse builds the options once and reuses them: closures are
// allocated a single time instead of on every call.
func BenchmarkPresetReuse(b *testing.B) {
	preset := []server.Option{
		server.WithTimeout(5 * time.Second),
		server.WithMaxConns(50),
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sink, _ = server.New(":8080", preset...)
	}
}
