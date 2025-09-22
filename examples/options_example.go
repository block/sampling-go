package main

import (
	"fmt"
	"strings"

	"github.com/block/sampling-go"
	"github.com/block/sampling-go/hashing"
)

// runOptionsExample demonstrates various configuration options available
// when creating a sampler, including different sampling rates and behaviors.
func runOptionsExample() {
	testData := []string{
		"a",
		"user123",
		"request456",
		"error789",
		"", // empty string to test invalid input handling
		"debug",
	}

	// Example 1: Low sampling rate (15%)
	fmt.Println("Example 1: Low sampling rate (15%)")
	lowRateSampler := sampling.NewSampler[string](
		sampling.WithHashFunc(hashing.DefaultStringHasher),
		sampling.WithStaticRate[string](0.15), // 15% sampling rate
	)

	fmt.Println("Input          | Take  | Hash       | MaxHash    | Bucket")
	fmt.Println(strings.Repeat("-", 60))
	for _, input := range testData {
		shouldTake, meta := lowRateSampler.SampleWithMeta(input)
		fmt.Printf("%-14s | %-5t | %10d | %10d | %6d\n",
			fmt.Sprintf("'%s'", input), shouldTake, meta.Hash, meta.MaxHash, meta.Bucket)
	}

	// Example 2: High sampling rate (90%) with skip invalid
	fmt.Println("\nExample 2: High sampling rate (90%) with WithSkipInvalid()")
	highRateSampler := sampling.NewSampler[string](
		sampling.WithHashFunc(hashing.DefaultStringHasher),
		sampling.WithStaticRate[string](0.9), // 90% sampling rate
		sampling.WithSkipInvalid[string](),   // Skip invalid inputs (empty strings)
	)

	fmt.Println("Input          | Take  | Valid | Hash       | MaxHash    | Bucket")
	fmt.Println(strings.Repeat("-", 70))
	for _, input := range testData {
		shouldTake, meta := highRateSampler.SampleWithMeta(input)
		fmt.Printf("%-14s | %-5t | %-5t | %10d | %10d | %6d\n",
			fmt.Sprintf("'%s'", input), shouldTake, meta.IsHashValid, meta.Hash, meta.MaxHash, meta.Bucket)
	}

	// Example 3: Custom max hash function (dynamic sampling rate)
	fmt.Println("\nExample 3: Dynamic sampling rate based on input length")

	// Custom max hash function that gives higher sampling rates to longer strings
	dynamicMaxHash := func(input string) uint32 {
		if len(input) == 0 {
			return 0 // 0% for empty strings
		}
		if len(input) < 5 {
			return hashing.ToMaxHash(0.1, 1.0) // 10% for short strings
		}
		if len(input) < 10 {
			return hashing.ToMaxHash(0.5, 1.0) // 50% for medium strings
		}
		return hashing.ToMaxHash(0.9, 1.0) // 90% for long strings
	}

	dynamicSampler := sampling.NewSampler[string](
		sampling.WithHashFunc(hashing.DefaultStringHasher),
		sampling.WithMaxHashFunc(dynamicMaxHash),
	)

	fmt.Println("Input          | Len | Rate | Take  | Hash       | MaxHash    | Bucket")
	fmt.Println(strings.Repeat("-", 75))
	for _, input := range testData {
		shouldTake, meta := dynamicSampler.SampleWithMeta(input)
		var rate string
		switch {
		case len(input) == 0:
			rate = "0%"
		case len(input) < 5:
			rate = "10%"
		case len(input) < 10:
			rate = "50%"
		default:
			rate = "90%"
		}
		fmt.Printf("%-14s | %3d | %-4s | %-5t | %10d | %10d | %6d\n",
			fmt.Sprintf("'%s'", input), len(input), rate, shouldTake, meta.Hash, meta.MaxHash, meta.Bucket)
	}

	// Example 4: Byte slice sampling
	fmt.Println("\nExample 4: Byte slice sampling")
	byteSampler := sampling.NewSampler[[]byte](
		sampling.WithHashFunc(hashing.DefaultBytesHasher),
		sampling.WithStaticRate[[]byte](0.3), // 30% sampling rate
	)

	byteData := [][]byte{
		[]byte("hello"),
		[]byte("world"),
		[]byte{}, // empty byte slice
		[]byte("longer message 123"),
	}

	fmt.Println("Input                     | Take  | Hash       | MaxHash    | Bucket")
	fmt.Println(strings.Repeat("-", 65))
	for _, input := range byteData {
		shouldTake, meta := byteSampler.SampleWithMeta(input)
		inputStr := string(input)
		if len(inputStr) == 0 {
			inputStr = "(empty)"
		}
		fmt.Printf("%-25s | %-5t | %10d | %10d | %6d\n",
			inputStr, shouldTake, meta.Hash, meta.MaxHash, meta.Bucket)
	}

	fmt.Println("\nKey takeaways:")
	fmt.Println("- WithStaticRate() sets a fixed sampling percentage")
	fmt.Println("- WithSkipInvalid() makes invalid inputs return false instead of true")
	fmt.Println("- WithMaxHashFunc() allows dynamic sampling rates based on input")
	fmt.Println("- The same configuration works with different data types (string, []byte)")
}
