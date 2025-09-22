package main

import (
	"fmt"
	"strings"

	"github.com/block/sampling-go"
	"github.com/block/sampling-go/hashing"
)

// runDefaultExample demonstrates the simplest usage of the sampling library
// with default settings and string inputs.
func runDefaultExample() {
	// Create a sampler with default settings
	// - Uses ZeroHash (always returns 0, false) by default
	// - Uses 100% sampling rate by default
	sampler := sampling.NewSampler[string]()

	// Test data - various strings
	testStrings := []string{
		"hello",
		"world",
		"sampling",
		"example",
		"", // empty string
	}

	fmt.Println("Testing with default sampler (ZeroHash + 100% rate):")
	for _, str := range testStrings {
		shouldTake, meta := sampler.SampleWithMeta(str)
		fmt.Printf("Input: %-10s | Take: %-5t | Valid: %-5t | Hash: %10d | MaxHash: %10d | Bucket: %2d\n",
			fmt.Sprintf("'%s'", str), shouldTake, meta.IsHashValid, meta.Hash, meta.MaxHash, meta.Bucket)
	}

	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("With DefaultStringHasher and 25% sampling rate:")

	// Create a more practical sampler with string hashing and 50% sampling
	practicalSampler := sampling.NewSampler[string](
		sampling.WithHashFunc(hashing.DefaultStringHasher),
		sampling.WithStaticRate[string](0.25), // 25% sampling rate
	)

	for _, str := range testStrings {
		shouldTake, meta := practicalSampler.SampleWithMeta(str)
		fmt.Printf("Input: %-10s | Take: %-5t | Valid: %-5t | Hash: %10d | MaxHash: %10d | Bucket: %2d\n",
			fmt.Sprintf("'%s'", str), shouldTake, meta.IsHashValid, meta.Hash, meta.MaxHash, meta.Bucket)
	}

	fmt.Println("\nNote: Empty strings have IsHashValid=false and Hash=0")
	fmt.Println("Bucket numbers range from 1-100 and help verify hash distribution")
}
