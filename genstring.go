package randx

import (
	"math/rand/v2"
)

// GenChars defines a charset used to generate random strings.
type GenChars string

const (
	Digits      GenChars = "0123456789"
	HexDigits   GenChars = Digits + "ABCDEF"
	Lowercase   GenChars = "abcdefghijklmnopqrstuvwxyz"
	Uppercase   GenChars = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	Alphabet    GenChars = Uppercase + Lowercase
	AlphaDigits GenChars = Alphabet + Digits
)

// New generates a random string of the given size using this charset.
func (cs GenChars) New(size int) string {
	res := make([]byte, size)
	for i := range res {
		res[i] = cs[rand.IntN(len(cs))]
	}
	return string(res)
}

// Shuffle returns a shuffled copy of this charset.
func (cs GenChars) Shuffle() string {
	return ShuffleString(string(cs))
}
