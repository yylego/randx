package randx

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGenChars_New(t *testing.T) {
	s := Digits.New(10)
	require.Len(t, s, 10)
	for _, c := range s {
		require.Contains(t, string(Digits), string(c))
	}
}

func TestGenChars_New_Alphabet(t *testing.T) {
	s := Alphabet.New(20)
	require.Len(t, s, 20)
	for _, c := range s {
		require.Contains(t, string(Alphabet), string(c))
	}
}

func TestGenChars_New_AlphaDigits(t *testing.T) {
	s := AlphaDigits.New(32)
	require.Len(t, s, 32)
	for _, c := range s {
		require.Contains(t, string(AlphaDigits), string(c))
	}
}

func TestGenChars_Shuffle(t *testing.T) {
	shuffled := Digits.Shuffle()
	require.Len(t, shuffled, len(Digits))
	require.ElementsMatch(t, []rune(string(Digits)), []rune(shuffled))
}

func TestGenChars_New_HexDigits(t *testing.T) {
	s := HexDigits.New(16)
	require.Len(t, s, 16)
	for _, c := range s {
		require.Contains(t, string(HexDigits), string(c))
	}
}
