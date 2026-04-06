package randx

import "math/rand/v2"

// ShuffleString returns a shuffled copy of the given string.
func ShuffleString(s string) string {
	a := []rune(s)
	rand.Shuffle(len(a), func(i, j int) {
		a[i], a[j] = a[j], a[i]
	})
	return string(a)
}

// ShuffleSlice shuffles the given slice in place.
func ShuffleSlice[T any](a []T) {
	rand.Shuffle(len(a), func(i, j int) {
		a[i], a[j] = a[j], a[i]
	})
}
