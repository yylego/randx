package randx

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestShuffleString(t *testing.T) {
	s := "abcdefghij"
	shuffled := ShuffleString(s)
	require.Len(t, shuffled, len(s))
	// same chars, not necessarily same sequence
	require.ElementsMatch(t, []rune(s), []rune(shuffled))
}

func TestShuffleSlice(t *testing.T) {
	a := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	orig := make([]int, len(a))
	copy(orig, a)
	ShuffleSlice(a)
	require.ElementsMatch(t, orig, a)
}
