package work

import "testing"

var (
	sinkInt int
	sinkStr string
)

func TestSameResults(t *testing.T) {
	for n := 0; n <= 25; n++ {
		if Fib(n) != FibFast(n) {
			t.Fatalf("n=%d: %d != %d", n, Fib(n), FibFast(n))
		}
	}
	if JoinSlow(500) != JoinFast(500) {
		t.Fatal("JoinSlow and JoinFast differ")
	}
}

func BenchmarkFib(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sinkInt = Fib(30)
	}
}

func BenchmarkFibFast(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sinkInt = FibFast(30)
	}
}

func BenchmarkJoinSlow(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sinkStr = JoinSlow(5000)
	}
}

func BenchmarkJoinFast(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sinkStr = JoinFast(5000)
	}
}
