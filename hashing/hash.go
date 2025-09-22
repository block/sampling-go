package hashing

import "hash/crc32"

// HashFunc is a generic function type that computes a hash value for any type T.
// It returns a uint32 hash value and a boolean indicating whether the hash is valid.
// The boolean is false for empty/zero values that cannot be meaningfully hashed.
type HashFunc[T any] func(v T) (uint32, bool)

var (
	// DefaultStringHasher is a pre-configured hash function for string values.
	// It uses CRC32 IEEE polynomial and returns false for empty strings.
	DefaultStringHasher HashFunc[string] = stringCRC32IEEE

	// DefaultBytesHasher is a pre-configured hash function for byte slice values.
	// It uses CRC32 IEEE polynomial and returns false for empty slices.
	DefaultBytesHasher HashFunc[[]byte] = byteCRC32IEEE
)

// ZeroHash returns a hash function that always returns 0 and false for any input.
// This is useful as a no-op hasher or for testing scenarios.
func ZeroHash[T any]() HashFunc[T] {
	return func(_ T) (uint32, bool) {
		return 0, false
	}
}

func stringCRC32IEEE(s string) (uint32, bool) {
	return byteCRC32IEEE([]byte(s))
}

func byteCRC32IEEE(b []byte) (uint32, bool) {
	if len(b) == 0 {
		return 0, false
	}
	return crc32.ChecksumIEEE(b), true
}
