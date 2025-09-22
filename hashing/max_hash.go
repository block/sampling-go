package hashing

import "math"

// MaxHashFunc is a generic function type that computes a maximum hash threshold for any type T.
// It returns a uint32 value representing the upper bound for hash-based sampling decisions.
type MaxHashFunc[T any] func(T) uint32

const (
	// MaxRate represents the maximum sampling rate (100%).
	MaxRate float64 = 1.0

	// MinRate represents the minimum sampling rate (0%).
	MinRate float64 = 0.0
)

// StaticMaxHash returns a MaxHashFunc that always returns the same max hash value
// regardless of the input. The max hash is computed from the given rate.
// This is useful for consistent sampling behavior across all inputs.
func StaticMaxHash[T any](rate float64) MaxHashFunc[T] {
	maxHash := ToMaxHash(rate, MaxRate)
	return func(_ T) uint32 {
		return maxHash
	}
}

// ToMaxHash converts a rate number, for example 0.05 (for 5%),
// to a max-hash number (0.05 * max(uint32))
// Both the rate and orDefaultRate must be within [0.0, 1.0] range.
func ToMaxHash(rate float64, orDefaultRate float64) uint32 {
	var validRate float64
	if rate >= MinRate && rate <= MaxRate {
		validRate = rate
	} else if orDefaultRate >= MinRate && orDefaultRate <= MaxRate {
		validRate = orDefaultRate
	} else {
		validRate = MaxRate
	}
	return uint32(math.Floor(validRate * math.MaxUint32))
}
