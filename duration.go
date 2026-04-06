package randx

import "time"

// DurationBetween returns a random duration in [a, b) or [b, a).
func DurationBetween(a, b time.Duration) time.Duration {
	return time.Duration(Int64Between(a.Nanoseconds(), b.Nanoseconds()))
}

// SecondsBetween returns a random duration in [a, b) seconds.
func SecondsBetween(a, b int) time.Duration {
	return time.Second * time.Duration(IntBetween(a, b))
}

// MillisBetween returns a random duration in [a, b) milliseconds.
func MillisBetween(a, b int) time.Duration {
	return time.Millisecond * time.Duration(IntBetween(a, b))
}

// MicrosBetween returns a random duration in [a, b) microseconds.
func MicrosBetween(a, b int) time.Duration {
	return time.Microsecond * time.Duration(IntBetween(a, b))
}

// MinutesBetween returns a random duration in [a, b) minutes.
func MinutesBetween(a, b int) time.Duration {
	return time.Minute * time.Duration(IntBetween(a, b))
}
