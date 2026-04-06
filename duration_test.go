package randx

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDurationBetween(t *testing.T) {
	a := 100 * time.Millisecond
	b := 200 * time.Millisecond
	for i := 0; i < 100; i++ {
		v := DurationBetween(a, b)
		require.GreaterOrEqual(t, v, a)
		require.Less(t, v, b)
	}
}

func TestSecondsBetween(t *testing.T) {
	for i := 0; i < 100; i++ {
		v := SecondsBetween(1, 5)
		require.GreaterOrEqual(t, v, 1*time.Second)
		require.Less(t, v, 5*time.Second)
	}
}

func TestMillisBetween(t *testing.T) {
	for i := 0; i < 100; i++ {
		v := MillisBetween(100, 500)
		require.GreaterOrEqual(t, v, 100*time.Millisecond)
		require.Less(t, v, 500*time.Millisecond)
	}
}

func TestMicrosBetween(t *testing.T) {
	for i := 0; i < 100; i++ {
		v := MicrosBetween(100, 500)
		require.GreaterOrEqual(t, v, 100*time.Microsecond)
		require.Less(t, v, 500*time.Microsecond)
	}
}

func TestMinutesBetween(t *testing.T) {
	for i := 0; i < 100; i++ {
		v := MinutesBetween(1, 10)
		require.GreaterOrEqual(t, v, 1*time.Minute)
		require.Less(t, v, 10*time.Minute)
	}
}
