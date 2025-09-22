package hashing

import (
	"fmt"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_StaticMaxHash(t *testing.T) {
	maxHashFunc := StaticMaxHash[string](0.5)
	expected := ToMaxHash(0.5, MaxRate)

	h1 := maxHashFunc("test1")
	h2 := maxHashFunc("test2")
	h3 := maxHashFunc("")

	assert.Equal(t, expected, h1)
	assert.Equal(t, expected, h2)
	assert.Equal(t, expected, h3)
	assert.Equal(t, h1, h2)
	assert.Equal(t, h2, h3)
}

func Test_ToMaxHash_ValidRates(t *testing.T) {
	// Test valid rates
	h1 := ToMaxHash(0.05, 1.0)
	h2 := ToMaxHash(0.5, 1.0)
	h3 := ToMaxHash(1.0, 1.0)
	h4 := ToMaxHash(0.0, 1.0)

	assert.True(t, 0 < h1 && h1 < math.MaxUint32)
	assert.True(t, h1 < h2)
	assert.Equal(t, uint32(math.MaxUint32), h3)
	assert.Equal(t, uint32(0), h4)
}

func Test_ToMaxHash_InvalidRates(t *testing.T) {
	h1 := ToMaxHash(-0.1, 0.5)
	h2 := ToMaxHash(1.5, 0.5)

	assert.True(t, h1 > 0 && h1 < uint32(math.MaxUint32))
	assert.True(t, h2 > 0 && h2 < uint32(math.MaxUint32))
}

func Test_ToMaxHash_InvalidRatesAndDefault(t *testing.T) {
	h1 := ToMaxHash(-0.1, -0.5)
	h2 := ToMaxHash(1.5, 1.5)

	assert.Equal(t, uint32(math.MaxUint32), h1)
	assert.Equal(t, uint32(math.MaxUint32), h2)
}

// Benchmarks for max_hash.go

func BenchmarkStaticMaxHash(b *testing.B) {
	testRates := []float64{0.0, 0.01, 0.05, 0.1, 0.25, 0.5, 0.75, 1.0}
	testInputs := []string{"", "short", "medium length string", "very long string with lots of characters"}

	for _, rate := range testRates {
		maxHashFunc := StaticMaxHash[string](rate)
		b.Run(fmt.Sprintf("Rate_%.2f", rate), func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				for _, input := range testInputs {
					maxHashFunc(input)
				}
			}
		})
	}
}

func BenchmarkToMaxHash(b *testing.B) {
	testCases := []struct {
		name          string
		rate          float64
		orDefaultRate float64
	}{
		{"ValidRate_0.05", 0.05, 1.0},
		{"ValidRate_0.5", 0.5, 1.0},
		{"ValidRate_1.0", 1.0, 1.0},
		{"InvalidRate_Negative", -0.1, 0.5},
		{"InvalidRate_TooHigh", 1.5, 0.5},
		{"BothInvalid", -0.1, 1.5},
		{"EdgeCase_Zero", 0.0, 1.0},
		{"EdgeCase_One", 1.0, 1.0},
	}

	for _, tc := range testCases {
		b.Run(tc.name, func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				ToMaxHash(tc.rate, tc.orDefaultRate)
			}
		})
	}
}

func BenchmarkToMaxHash_Allocation(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		ToMaxHash(0.5, 1.0)
	}
}

func BenchmarkMaxHashFunc_Creation(b *testing.B) {
	rates := []float64{0.01, 0.05, 0.1, 0.25, 0.5, 0.75, 1.0}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, rate := range rates {
			StaticMaxHash[string](rate)
		}
	}
}

func BenchmarkMaxHashFunc_Execution(b *testing.B) {
	maxHashFunc := StaticMaxHash[string](0.5)
	testInputs := []string{
		"",
		"a",
		"short string",
		"medium length string for testing",
		"very long string with many characters to test performance",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, input := range testInputs {
			maxHashFunc(input)
		}
	}
}

func BenchmarkMaxHashFunc_Comparison(b *testing.B) {
	// Compare different rate functions
	lowRate := StaticMaxHash[string](0.05)
	mediumRate := StaticMaxHash[string](0.5)
	highRate := StaticMaxHash[string](0.95)

	testInput := "benchmark test string"

	b.Run("LowRate_5%", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			lowRate(testInput)
		}
	})

	b.Run("MediumRate_50%", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			mediumRate(testInput)
		}
	})

	b.Run("HighRate_95%", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			highRate(testInput)
		}
	})
}

func BenchmarkMaxHashFunc_DifferentTypes(b *testing.B) {
	stringFunc := StaticMaxHash[string](0.5)
	intFunc := StaticMaxHash[int](0.5)
	bytesFunc := StaticMaxHash[[]byte](0.5)

	b.Run("String", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			stringFunc("test string")
		}
	})

	b.Run("Int", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			intFunc(12345)
		}
	})

	b.Run("Bytes", func(b *testing.B) {
		testBytes := []byte("test bytes")
		for i := 0; i < b.N; i++ {
			bytesFunc(testBytes)
		}
	})
}
