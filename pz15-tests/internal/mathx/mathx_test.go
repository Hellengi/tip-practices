package mathx

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSum_Table(t *testing.T) {
	cases := []struct{ a, b, want int }{
		{2, 3, 5},
		{10, -5, 5},
		{-4, -6, -10},
		{0, 0, 0},
	}
	for _, c := range cases {
		if got := Sum(c.a, c.b); got != c.want {
			t.Errorf("Sum(%d, %d) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestDivide_OkAndError(t *testing.T) {
	got, err := Divide(10, 2)
	require.NoError(t, err)
	assert.Equal(t, 5, got)

	got, err = Divide(-7, 2)
	require.NoError(t, err)
	assert.Equal(t, -3, got)

	_, err = Divide(10, 0)
	assert.ErrorIs(t, err, ErrDivideByZero)
}

func TestMustDivide(t *testing.T) {
	assert.Equal(t, 4, MustDivide(8, 2))
	require.PanicsWithError(t, "divide by zero", func() { MustDivide(1, 0) })
}

var sink int

func BenchmarkSum(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = Sum(i, 456)
	}
}

func BenchmarkDivide(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink, _ = Divide(i, 7)
	}
}
