package randx

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIntBetween(t *testing.T) {
	for i := 0; i < 100; i++ {
		v := IntBetween(10, 20)
		require.GreaterOrEqual(t, v, 10)
		require.Less(t, v, 20)
	}
}

func TestIntBetween_Same(t *testing.T) {
	require.Equal(t, 5, IntBetween(5, 5))
}

func TestIntBetween_Reversed(t *testing.T) {
	for i := 0; i < 100; i++ {
		v := IntBetween(20, 10)
		require.GreaterOrEqual(t, v, 10)
		require.Less(t, v, 20)
	}
}

func TestInt64Between(t *testing.T) {
	for i := 0; i < 100; i++ {
		v := Int64Between(100, 200)
		require.GreaterOrEqual(t, v, int64(100))
		require.Less(t, v, int64(200))
	}
}

func TestUint64Between(t *testing.T) {
	for i := 0; i < 100; i++ {
		v := Uint64Between(100, 200)
		require.GreaterOrEqual(t, v, uint64(100))
		require.Less(t, v, uint64(200))
	}
}

func TestFloat64Between(t *testing.T) {
	for i := 0; i < 100; i++ {
		v := Float64Between(1.0, 2.0)
		require.GreaterOrEqual(t, v, 1.0)
		require.Less(t, v, 2.0)
	}
}

func TestIntSign(t *testing.T) {
	pos, neg := 0, 0
	for i := 0; i < 1000; i++ {
		s := IntSign()
		require.Contains(t, []int{-1, +1}, s)
		if s > 0 {
			pos++
		} else {
			neg++
		}
	}
	require.Greater(t, pos, 0)
	require.Greater(t, neg, 0)
}

func TestBoolean(t *testing.T) {
	trueCount := 0
	for i := 0; i < 1000; i++ {
		if Boolean() {
			trueCount++
		}
	}
	require.Greater(t, trueCount, 0)
	require.Less(t, trueCount, 1000)
}

func TestRateBoolean(t *testing.T) {
	trueCount := 0
	for i := 0; i < 10000; i++ {
		if RateBoolean(10, 3) {
			trueCount++
		}
	}
	require.Greater(t, trueCount, 1000)
	require.Less(t, trueCount, 5000)
}

func TestPercentBoolean(t *testing.T) {
	trueCount := 0
	for i := 0; i < 10000; i++ {
		if PercentBoolean(50) {
			trueCount++
		}
	}
	require.Greater(t, trueCount, 3000)
	require.Less(t, trueCount, 7000)
}

func TestIntPerm(t *testing.T) {
	p := IntPerm(10)
	require.Len(t, p, 10)
	seen := make(map[int]bool)
	for _, v := range p {
		require.GreaterOrEqual(t, v, 0)
		require.Less(t, v, 10)
		require.False(t, seen[v])
		seen[v] = true
	}
}

func TestChoose(t *testing.T) {
	items := []string{"a", "b", "c", "d"}
	seen := make(map[string]bool)
	for i := 0; i < 100; i++ {
		v := Choose(items)
		require.Contains(t, items, v)
		seen[v] = true
	}
	require.Greater(t, len(seen), 1)
}
