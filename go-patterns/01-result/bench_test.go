package result_test

import "testing"

// Sink prevents the compiler from optimizing the calls away.
var sink Receipt

func BenchmarkClassic(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sink, _ = processClassic("3")
	}
}

func BenchmarkResult(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sink, _ = processResult("3").Get()
	}
}

func BenchmarkClassicError(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sink, _ = processClassic("500")
	}
}

func BenchmarkResultError(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sink, _ = processResult("500").Get()
	}
}
