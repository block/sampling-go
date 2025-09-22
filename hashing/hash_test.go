package hashing

import (
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_String_Hash_Basic(t *testing.T) {
	h1, isOk1 := DefaultStringHasher("")
	h2, isOk2 := DefaultStringHasher("a")
	// very long string
	h3, isOk3 := DefaultStringHasher(strings.Repeat("a", 10_000))

	assert.Equal(t, uint32(0), h1)
	assert.False(t, isOk1)
	assert.True(t, h2 > uint32(0) && h2 < math.MaxUint32)
	assert.True(t, isOk2)
	assert.True(t, h3 > uint32(0) && h3 < math.MaxUint32)
	assert.True(t, isOk3)
}

func Test_String_Hash_is_consistent(t *testing.T) {
	h1, isOk1 := DefaultStringHasher("abc")
	h2, isOk2 := DefaultStringHasher("abc")
	h3, isOk3 := DefaultStringHasher("xyz")

	assert.Equal(t, h1, h2)
	assert.NotEqual(t, h1, h3)
	assert.True(t, isOk1 && isOk2 && isOk3)
}

func Test_Bytes_Hash_Basic(t *testing.T) {
	h1, isOk1 := DefaultBytesHasher([]byte{})
	h2, isOk2 := DefaultBytesHasher([]byte("a"))
	h3, isOk3 := DefaultBytesHasher([]byte("test data"))

	assert.Equal(t, uint32(0), h1)
	assert.False(t, isOk1)
	assert.True(t, h2 > uint32(0) && h2 < math.MaxUint32)
	assert.True(t, isOk2)
	assert.True(t, h3 > uint32(0) && h3 < math.MaxUint32)
	assert.True(t, isOk3)
}

func Test_Bytes_Hash_is_consistent(t *testing.T) {
	data := []byte("test data")
	h1, isOk1 := DefaultBytesHasher(data)
	h2, isOk2 := DefaultBytesHasher(data)
	h3, isOk3 := DefaultBytesHasher([]byte("different data"))

	assert.Equal(t, h1, h2)
	assert.NotEqual(t, h1, h3)
	assert.True(t, isOk1 && isOk2 && isOk3)
}

func Test_ZeroHash(t *testing.T) {
	zeroHashFunc := ZeroHash[string]()
	h1, isOk1 := zeroHashFunc("any string")
	h2, isOk2 := zeroHashFunc("")

	assert.Equal(t, uint32(0), h1)
	assert.False(t, isOk1)
	assert.Equal(t, uint32(0), h2)
	assert.False(t, isOk2)
}

// Benchmarks for hash.go

func BenchmarkDefaultStringHasher(b *testing.B) {
	testCases := []struct {
		name string
		data string
	}{
		{"Empty", ""},
		{"Short", "test"},
		{"Medium", "this is a medium length string for testing"},
		{"Long", strings.Repeat("abcdefghijklmnopqrstuvwxyz", 100)},
		{"VeryLong", strings.Repeat("Lorem ipsum dolor sit amet, consectetur adipiscing elit. ", 1000)},
	}

	for _, tc := range testCases {
		b.Run(tc.name, func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				DefaultStringHasher(tc.data)
			}
		})
	}
}

func BenchmarkDefaultBytesHasher(b *testing.B) {
	testCases := []struct {
		name string
		data []byte
	}{
		{"Empty", []byte{}},
		{"Small", []byte("test")},
		{"Medium", []byte("this is a medium length byte slice for testing hash performance")},
		{"Large", make([]byte, 1024)},
		{"VeryLarge", make([]byte, 10240)},
	}

	// Initialize large byte slices with some data
	for i := range testCases[3].data {
		testCases[3].data[i] = byte(i % 256)
	}
	for i := range testCases[4].data {
		testCases[4].data[i] = byte(i % 256)
	}

	for _, tc := range testCases {
		b.Run(tc.name, func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				DefaultBytesHasher(tc.data)
			}
		})
	}
}

func BenchmarkZeroHash(b *testing.B) {
	zeroHashFunc := ZeroHash[string]()
	testStrings := []string{
		"",
		"short",
		"medium length string",
		strings.Repeat("long string ", 100),
	}

	for _, str := range testStrings {
		b.Run("String_"+str[:minInt(len(str), 10)], func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				zeroHashFunc(str)
			}
		})
	}
}

func BenchmarkHashFuncComparison(b *testing.B) {
	testString := "benchmark test string for hash function comparison"
	testBytes := []byte(testString)
	zeroHashFunc := ZeroHash[string]()

	b.Run("StringHasher", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			DefaultStringHasher(testString)
		}
	})

	b.Run("BytesHasher", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			DefaultBytesHasher(testBytes)
		}
	})

	b.Run("ZeroHasher", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			zeroHashFunc(testString)
		}
	})
}

func BenchmarkStringHasher_Allocation(b *testing.B) {
	testString := "allocation test string"

	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		DefaultStringHasher(testString)
	}
}

func BenchmarkBytesHasher_Allocation(b *testing.B) {
	testBytes := []byte("allocation test bytes")

	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		DefaultBytesHasher(testBytes)
	}
}

// Helper function for Go versions that don't have min built-in
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
