package randx

import (
	"math/rand/v2"
)

// IntBetween returns a random int in [a, b) or [b, a) depending on which is smaller.
func IntBetween(a, b int) int {
	if a == b {
		return a
	}
	if a > b {
		a, b = b, a
	}
	return a + rand.IntN(b-a)
}

// Int64Between returns a random int64 in [a, b) or [b, a).
func Int64Between(a, b int64) int64 {
	if a == b {
		return a
	}
	if a > b {
		a, b = b, a
	}
	return a + rand.Int64N(b-a)
}

// Uint64Between returns a random uint64 in [a, b) or [b, a).
func Uint64Between(a, b uint64) uint64 {
	if a == b {
		return a
	}
	if a > b {
		a, b = b, a
	}
	return a + rand.Uint64N(b-a)
}

// Float64Between returns a random float64 in [a, b).
func Float64Between(a, b float64) float64 {
	if a > b {
		a, b = b, a
	}
	return a + (b-a)*rand.Float64()
}

// IntSign returns +1 or -1 at random.
func IntSign() int {
	if rand.IntN(2) == 0 {
		return +1
	}
	return -1
}

// Boolean returns true or false at random.
func Boolean() bool {
	return rand.IntN(2) == 0
}

// RateBoolean returns true with v/n chance.
func RateBoolean(n, v int) bool {
	return rand.IntN(n) < v
}

// PercentBoolean returns true with v% chance.
func PercentBoolean(v int) bool {
	return rand.IntN(100) < v
}

// IntPerm returns a random sequence of [0, n).
func IntPerm(n int) []int {
	return rand.Perm(n)
}

// Choose returns a random element from the given slice.
func Choose[T any](a []T) T {
	return a[rand.IntN(len(a))]
}
