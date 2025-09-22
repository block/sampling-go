package sampling

import (
	"fmt"
	"hash/crc32"
	"math"
	"testing"

	"github.com/block/sampling-go/hashing"

	"github.com/stretchr/testify/assert"
)

func TestNewSampler(t *testing.T) {
	fakeHasher := mockHash(100, false)
	fakeMaxHash := mockMaxHash(200)

	var tests = []struct {
		name            string
		create          func() *sampler[string]
		equals          bool
		expectedHash    uint32
		expectedMaxHash uint32
	}{
		{
			name: "default",
			create: func() *sampler[string] {
				return NewSampler[string]()
			},
			expectedHash:    0,
			expectedMaxHash: math.MaxUint32,
		},
		{
			name: "WithHashFunc",
			create: func() *sampler[string] {
				return NewSampler(WithHashFunc(fakeHasher))
			},
			expectedHash:    100,
			expectedMaxHash: math.MaxUint32,
		},
		{
			name: "WithMaxHashFunc",
			create: func() *sampler[string] {
				return NewSampler(WithMaxHashFunc(fakeMaxHash))
			},
			expectedHash:    0,
			expectedMaxHash: 200,
		},
		{
			name: "WithStaticRate",
			create: func() *sampler[string] {
				return NewSampler(WithStaticRate[string](0.5))
			},
			expectedHash:    0,
			expectedMaxHash: 2147483647, // ~(math.MaxUint32 / 2)
		},
		{
			name: "last one wins: WithMaxHashFunc, WithStaticRate",
			create: func() *sampler[string] {
				return NewSampler[string](
					WithHashFunc(fakeHasher),
					WithMaxHashFunc(fakeMaxHash),
					WithStaticRate[string](0.5),
				)
			},
			expectedHash:    100,
			expectedMaxHash: 2147483647, // ~(math.MaxUint32 / 2)
		},
		{
			name: "last one wins: WithStaticRate, WithMaxHashFunc",
			create: func() *sampler[string] {
				return NewSampler[string](
					WithHashFunc(fakeHasher),
					WithStaticRate[string](0.5),
					WithMaxHashFunc(fakeMaxHash),
				)
			},
			expectedHash:    100,
			expectedMaxHash: 200,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := tt.create()

			item := "test"
			actualMaxHash := s.maxHash(item)
			assert.Equal(t, tt.expectedMaxHash, actualMaxHash)

			actualHash, _ := s.hasher(item)
			assert.Equal(t, tt.expectedHash, actualHash)
		})
	}
}

func TestSampler_All(t *testing.T) {
	var tests = []struct {
		name           string
		isHashValid    bool
		hashValue      uint32
		maxHash        uint32
		setSkipInvalid bool
		expected       bool
		expectedMeta   Meta
	}{
		{
			name:        "valid hash < maxHash",
			isHashValid: true,
			hashValue:   100,
			maxHash:     200,
			expected:    true,
			expectedMeta: Meta{
				IsHashValid: true,
				Bucket:      1,
				Hash:        100,
				MaxHash:     200,
			},
		},
		{
			name:        "valid hash == maxHash",
			isHashValid: true,
			hashValue:   200,
			maxHash:     200,
			expected:    true,
			expectedMeta: Meta{
				IsHashValid: true,
				Bucket:      1,
				Hash:        200,
				MaxHash:     200,
			},
		},
		{
			name:        "valid hash > maxHash",
			isHashValid: true,
			hashValue:   300,
			maxHash:     200,
			expected:    false,
			expectedMeta: Meta{
				IsHashValid: true,
				Bucket:      1,
				Hash:        300,
				MaxHash:     200,
			},
		},
		{
			name:        "valid hash=0 and maxHash=0",
			isHashValid: true,
			hashValue:   0,
			maxHash:     0,
			expected:    false,
			expectedMeta: Meta{
				IsHashValid: true,
				Bucket:      1,
				Hash:        0,
				MaxHash:     0,
			},
		},
		{
			name:        "valid hash=0 and maxHash=1",
			isHashValid: true,
			hashValue:   0,
			maxHash:     1,
			expected:    true,
			expectedMeta: Meta{
				IsHashValid: true,
				Bucket:      1,
				Hash:        0,
				MaxHash:     1,
			},
		},
		{
			name:        "valid hash=1 and maxHash=0",
			isHashValid: true,
			hashValue:   1,
			maxHash:     0,
			expected:    false,
			expectedMeta: Meta{
				IsHashValid: true,
				Bucket:      1,
				Hash:        1,
				MaxHash:     0,
			},
		},
		{
			name:        "valid hash=MaxUint32-1 and maxHash=MaxUint32",
			isHashValid: true,
			hashValue:   math.MaxUint32 - 1,
			maxHash:     math.MaxUint32,
			expected:    true,
			expectedMeta: Meta{
				IsHashValid: true,
				Bucket:      100,
				Hash:        math.MaxUint32 - 1,
				MaxHash:     math.MaxUint32,
			},
		},
		{
			name:        "valid hash=MaxUint32 and maxHash=MaxUint32",
			isHashValid: true,
			hashValue:   math.MaxUint32,
			maxHash:     math.MaxUint32,
			expected:    true,
			expectedMeta: Meta{
				IsHashValid: true,
				Bucket:      100,
				Hash:        math.MaxUint32,
				MaxHash:     math.MaxUint32,
			},
		},
		{
			name:        "valid hash=MaxUint32 and maxHash=MaxUint32-1",
			isHashValid: true,
			hashValue:   math.MaxUint32,
			maxHash:     math.MaxUint32 - 1,
			expected:    false,
			expectedMeta: Meta{
				IsHashValid: true,
				Bucket:      100,
				Hash:        math.MaxUint32,
				MaxHash:     math.MaxUint32 - 1,
			},
		},
		{
			name:        "invalid hash < maxHash",
			isHashValid: false,
			hashValue:   100,
			maxHash:     200,
			expected:    true,
			expectedMeta: Meta{
				IsHashValid: false,
				Bucket:      0,
				Hash:        100,
				MaxHash:     200,
			},
		},
		{
			name:        "invalid hash == maxHash",
			isHashValid: false,
			hashValue:   200,
			maxHash:     200,
			expected:    true,
			expectedMeta: Meta{
				IsHashValid: false,
				Bucket:      0,
				Hash:        200,
				MaxHash:     200,
			},
		},
		{
			name:        "invalid hash > maxHash",
			isHashValid: false,
			hashValue:   300,
			maxHash:     200,
			expected:    true,
			expectedMeta: Meta{
				IsHashValid: false,
				Bucket:      0,
				Hash:        300,
				MaxHash:     200,
			},
		},
		{
			name:        "invalid hash=0 and maxHash=0",
			isHashValid: false,
			hashValue:   0,
			maxHash:     0,
			expected:    false,
			expectedMeta: Meta{
				IsHashValid: false,
				Bucket:      0,
				Hash:        0,
				MaxHash:     0,
			},
		},
		{
			name:        "invalid hash=0 and maxHash=1",
			isHashValid: false,
			hashValue:   0,
			maxHash:     1,
			expected:    true,
			expectedMeta: Meta{
				IsHashValid: false,
				Bucket:      0,
				Hash:        0,
				MaxHash:     1,
			},
		},
		{
			name:        "invalid hash=1 and maxHash=0",
			isHashValid: false,
			hashValue:   1,
			maxHash:     0,
			expected:    false,
			expectedMeta: Meta{
				IsHashValid: false,
				Bucket:      0,
				Hash:        1,
				MaxHash:     0,
			},
		},
		{
			name:        "invalid hash=MaxUint32-1 and maxHash=MaxUint32",
			isHashValid: false,
			hashValue:   math.MaxUint32 - 1,
			maxHash:     math.MaxUint32,
			expected:    true,
			expectedMeta: Meta{
				IsHashValid: false,
				Bucket:      0,
				Hash:        math.MaxUint32 - 1,
				MaxHash:     math.MaxUint32,
			},
		},
		{
			name:        "invalid hash=MaxUint32 and maxHash=MaxUint32",
			isHashValid: false,
			hashValue:   math.MaxUint32,
			maxHash:     math.MaxUint32,
			expected:    true,
			expectedMeta: Meta{
				IsHashValid: false,
				Bucket:      0,
				Hash:        math.MaxUint32,
				MaxHash:     math.MaxUint32,
			},
		},
		{
			name:        "invalid hash=MaxUint32 and maxHash=MaxUint32-1",
			isHashValid: false,
			hashValue:   math.MaxUint32,
			maxHash:     math.MaxUint32 - 1,
			expected:    true,
			expectedMeta: Meta{
				IsHashValid: false,
				Bucket:      0,
				Hash:        math.MaxUint32,
				MaxHash:     math.MaxUint32 - 1,
			},
		},
		{
			name:           "invalid hash=0 and maxHash=0, skipInvalid",
			isHashValid:    false,
			hashValue:      0,
			maxHash:        0,
			setSkipInvalid: true,
			expected:       false,
			expectedMeta: Meta{
				IsHashValid: false,
				Bucket:      0,
				Hash:        0,
				MaxHash:     0,
			},
		},
		{
			name:           "invalid hash=0 and maxHash=MaxUint32, skipInvalid",
			isHashValid:    false,
			hashValue:      0,
			maxHash:        math.MaxUint32,
			setSkipInvalid: true,
			expected:       false,
			expectedMeta: Meta{
				IsHashValid: false,
				Bucket:      0,
				Hash:        0,
				MaxHash:     math.MaxUint32,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			hasher := mockHash(tt.hashValue, tt.isHashValid)
			maxHash := mockMaxHash(tt.maxHash)
			opts := []SamplerOption[string]{
				WithHashFunc(hasher),
				WithMaxHashFunc(maxHash),
			}
			if tt.setSkipInvalid {
				opts = append(opts, WithSkipInvalid[string]())
			}
			s := NewSampler(opts...)

			result := s.Sample("test")
			assert.Equal(t, tt.expected, result)

			result2, meta := s.SampleWithMeta("test")
			assert.Equal(t, tt.expected, result2)
			assert.Equal(t, tt.expectedMeta, meta)
			assert.Equal(t, tt.isHashValid, meta.IsHashValid, "IsHashValid should match hash validity")
			assert.Equal(t, tt.hashValue, meta.Hash, "Hash should match input")
			assert.Equal(t, tt.maxHash, meta.MaxHash, "MaxHash should match input")
		})
	}
}

func TestBucketFor(t *testing.T) {
	tests := []struct {
		name         string
		hash         uint32
		expectBucket int32
	}{
		{
			name:         "zero hash",
			hash:         0,
			expectBucket: 1,
		},
		{
			name:         "small hash",
			hash:         100,
			expectBucket: 1,
		},
		{
			name:         "medium hash",
			hash:         100_000,
			expectBucket: 1,
		},
		{
			name:         "large hash",
			hash:         100_000_000,
			expectBucket: 3,
		},
		{
			name:         "max uint32",
			hash:         math.MaxUint32,
			expectBucket: 100,
		},
		{
			name:         "half of uint32",
			hash:         math.MaxUint32 / 2,
			expectBucket: 50,
		},
		{
			name:         "quarter of max uint32",
			hash:         math.MaxUint32 / 4,
			expectBucket: 25,
		},
		{
			name:         "three quarters of max uint32",
			hash:         (math.MaxUint32 / 4) * 3,
			expectBucket: 75,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := bucketFor(tt.hash)
			assert.Equal(t, tt.expectBucket, result)
		})
	}
}

func TestBucketFor_Distribution(t *testing.T) {
	// Test that bucketFor produces values in the expected range [1, 100]
	testValues := []uint32{
		0,
		1,
		math.MaxUint32 / 100,
		math.MaxUint32 / 50,
		math.MaxUint32 / 10,
		math.MaxUint32 / 4,
		math.MaxUint32 / 2,
		math.MaxUint32 - 1,
		math.MaxUint32,
	}

	for _, hash := range testValues {
		bucket := bucketFor(hash)
		assert.True(t, bucket > 0 && bucket <= 100,
			"Bucket %d for hash %d should be between 1 and 100", bucket, hash)
	}
}

func TestSampler_WithRealStringHasher(t *testing.T) {
	// Integration test with the real string hasher
	s := NewSampler(
		WithHashFunc(hashing.DefaultStringHasher),
		WithSkipInvalid[string](),
	)

	// Test with empty string (should not be sampled due to invalid hash)
	shouldTake1, meta1 := s.SampleWithMeta("")
	assert.False(t, shouldTake1, "Empty string should not produce valid hash")
	assert.Equal(t, uint32(0), meta1.Hash, "Empty string hash should be 0")
	assert.Equal(t, int32(0), meta1.Bucket, "Invalid hash should have bucket=0")

	// Test with non-empty string
	shouldTake2, meta2 := s.SampleWithMeta("test-message")
	assert.True(t, shouldTake2, "Non-empty string should produce valid hash")
	assert.True(t, meta2.Hash > 0, "Non-empty string should produce non-zero hash")
	assert.Equal(t, uint32(math.MaxUint32), meta2.MaxHash, "MaxHash should be MaxUint32")
	assert.True(t, meta2.Bucket >= 0 && meta2.Bucket <= 100, "Bucket should be in range [0, 100]")

	// Test consistency - same input should produce same result
	shouldTake3, meta3 := s.SampleWithMeta("test-message")
	assert.Equal(t, meta2.Hash, meta3.Hash, "Same input should produce same hash")
	assert.Equal(t, meta2.Bucket, meta3.Bucket, "Same input should produce same bucket")
	assert.Equal(t, shouldTake2, shouldTake3, "Same input should produce same sampling decision")
}

// TestEvent represents a custom struct for testing sampling functionality
type TestEvent struct {
	ID        int
	EventType string
	UserID    string
	Timestamp int64
	Priority  int
}

// testEventHasher is a custom hash function for TestEvent structs
func testEventHasher(event TestEvent) (uint32, bool) {
	// Don't hash events with invalid data
	if event.ID <= 0 || event.EventType == "" || event.UserID == "" {
		return 0, false
	}

	// Create a composite string from event data
	composite := fmt.Sprintf("%d:%s:%s:%d:%d",
		event.ID, event.EventType, event.UserID, event.Timestamp, event.Priority)

	// Use CRC32 to hash the composite string
	hash := crc32.ChecksumIEEE([]byte(composite))
	return hash, true
}

// priorityAwareMaxHash gives different sampling rates based on event priority
func priorityAwareMaxHash(event TestEvent) uint32 {
	if event.ID <= 0 || event.EventType == "" || event.UserID == "" {
		return 0 // Don't sample invalid events
	}

	switch {
	case event.Priority >= 9: // Critical events
		return hashing.ToMaxHash(1.0, 1.0) // 100% sampling
	case event.Priority >= 7: // High priority events
		return hashing.ToMaxHash(0.8, 1.0) // 80% sampling
	case event.Priority >= 4: // Medium priority events
		return hashing.ToMaxHash(0.3, 1.0) // 30% sampling
	default: // Low priority events
		return hashing.ToMaxHash(0.1, 1.0) // 10% sampling
	}
}

func TestSampler_WithCustomStruct(t *testing.T) {
	// Test data with various event types and priorities
	testEvents := []TestEvent{
		{ID: 1, EventType: "error", UserID: "user123", Timestamp: 1640995200, Priority: 10},  // Critical
		{ID: 2, EventType: "warning", UserID: "user456", Timestamp: 1640995260, Priority: 7}, // High
		{ID: 3, EventType: "info", UserID: "user789", Timestamp: 1640995320, Priority: 5},    // Medium
		{ID: 4, EventType: "debug", UserID: "user101", Timestamp: 1640995380, Priority: 2},   // Low
		{ID: 0, EventType: "", UserID: "", Timestamp: 0, Priority: 0},                        // Invalid
		{ID: 5, EventType: "trace", UserID: "user202", Timestamp: 1640995440, Priority: 1},   // Low
	}

	t.Run("basic custom struct sampling", func(t *testing.T) {
		// Create sampler with custom hash function and 50% static rate
		s := NewSampler[TestEvent](
			WithHashFunc(testEventHasher),
			WithStaticRate[TestEvent](0.5), // 50% sampling rate for all events
		)

		for _, event := range testEvents {
			shouldTake, meta := s.SampleWithMeta(event)

			// Validate metadata consistency
			assert.Equal(t, shouldTake, meta.Hash <= meta.MaxHash && meta.MaxHash > 0,
				"Sampling decision should match hash <= maxHash logic for event %+v", event)

			if event.ID <= 0 || event.EventType == "" || event.UserID == "" {
				// Invalid events should have invalid hash
				assert.False(t, meta.IsHashValid, "Invalid event should have IsHashValid=false")
				assert.Equal(t, uint32(0), meta.Hash, "Invalid event should have Hash=0")
				assert.Equal(t, int32(0), meta.Bucket, "Invalid event should have Bucket=0")
			} else {
				// Valid events should have valid hash
				assert.True(t, meta.IsHashValid, "Valid event should have IsHashValid=true")
				assert.True(t, meta.Hash > 0, "Valid event should have Hash > 0")
				assert.True(t, meta.Bucket >= 1 && meta.Bucket <= 100, "Valid event should have Bucket in [1,100]")
			}
		}
	})

	t.Run("priority-aware sampling", func(t *testing.T) {
		// Create sampler with priority-aware max hash function
		s := NewSampler[TestEvent](
			WithHashFunc(testEventHasher),
			WithMaxHashFunc(priorityAwareMaxHash),
			WithSkipInvalid[TestEvent](), // Skip invalid events
		)

		expectedRates := map[int]float64{
			10: 1.0, // Critical: 100%
			7:  0.8, // High: 80%
			5:  0.3, // Medium: 30%
			2:  0.1, // Low: 10%
			1:  0.1, // Low: 10%
		}

		for _, event := range testEvents {
			shouldTake, meta := s.SampleWithMeta(event)

			if event.ID <= 0 || event.EventType == "" || event.UserID == "" {
				// Invalid events should be skipped
				assert.False(t, shouldTake, "Invalid event should be skipped with WithSkipInvalid")
				assert.Equal(t, uint32(0), meta.MaxHash, "Invalid event should have MaxHash=0")
			} else {
				// Valid events should have appropriate max hash based on priority
				expectedRate := expectedRates[event.Priority]
				expectedMaxHash := hashing.ToMaxHash(expectedRate, 1.0)
				assert.Equal(t, expectedMaxHash, meta.MaxHash,
					"Event with priority %d should have MaxHash for rate %.1f", event.Priority, expectedRate)

				// Sampling decision should be consistent with hash comparison
				expectedDecision := meta.Hash <= meta.MaxHash
				assert.Equal(t, expectedDecision, shouldTake,
					"Sampling decision should match hash <= maxHash for event %+v", event)
			}
		}
	})

	t.Run("hash consistency", func(t *testing.T) {
		s := NewSampler[TestEvent](
			WithHashFunc(testEventHasher),
			WithMaxHashFunc(priorityAwareMaxHash),
		)

		testEvent := TestEvent{
			ID: 100, EventType: "test", UserID: "testuser",
			Timestamp: 1640995500, Priority: 8,
		}

		// Sample the same event multiple times
		var results []bool
		var hashes []uint32
		var buckets []int32

		for i := 0; i < 5; i++ {
			shouldTake, meta := s.SampleWithMeta(testEvent)
			results = append(results, shouldTake)
			hashes = append(hashes, meta.Hash)
			buckets = append(buckets, meta.Bucket)
		}

		// All results should be identical
		for i := 1; i < len(results); i++ {
			assert.Equal(t, results[0], results[i], "Sampling decision should be consistent")
			assert.Equal(t, hashes[0], hashes[i], "Hash should be consistent")
			assert.Equal(t, buckets[0], buckets[i], "Bucket should be consistent")
		}
	})

	t.Run("different events produce different hashes", func(t *testing.T) {
		s := NewSampler[TestEvent](
			WithHashFunc(testEventHasher),
			WithStaticRate[TestEvent](0.5),
		)

		event1 := TestEvent{ID: 1, EventType: "error", UserID: "user1", Timestamp: 1000, Priority: 5}
		event2 := TestEvent{ID: 2, EventType: "error", UserID: "user1", Timestamp: 1000, Priority: 5}
		event3 := TestEvent{ID: 1, EventType: "warning", UserID: "user1", Timestamp: 1000, Priority: 5}

		_, meta1 := s.SampleWithMeta(event1)
		_, meta2 := s.SampleWithMeta(event2)
		_, meta3 := s.SampleWithMeta(event3)

		// Different events should produce different hashes
		assert.NotEqual(t, meta1.Hash, meta2.Hash, "Events with different IDs should have different hashes")
		assert.NotEqual(t, meta1.Hash, meta3.Hash, "Events with different types should have different hashes")
		assert.NotEqual(t, meta2.Hash, meta3.Hash, "All three events should have different hashes")
	})
}

// testEventPointerHasher is a custom hash function for *TestEvent pointers
func testEventPointerHasher(event *TestEvent) (uint32, bool) {
	// Handle nil pointer
	if event == nil {
		return 0, false
	}

	// Don't hash events with invalid data
	if event.ID <= 0 || event.EventType == "" || event.UserID == "" {
		return 0, false
	}

	// Create a composite string from event data (same logic as struct version)
	composite := fmt.Sprintf("%d:%s:%s:%d:%d",
		event.ID, event.EventType, event.UserID, event.Timestamp, event.Priority)

	// Use CRC32 to hash the composite string
	hash := crc32.ChecksumIEEE([]byte(composite))
	return hash, true
}

// priorityAwareMaxHashPointer gives different sampling rates based on event priority for pointers
func priorityAwareMaxHashPointer(event *TestEvent) uint32 {
	// Handle nil pointer
	if event == nil {
		return 0
	}

	if event.ID <= 0 || event.EventType == "" || event.UserID == "" {
		return 0 // Don't sample invalid events
	}

	switch {
	case event.Priority >= 9: // Critical events
		return hashing.ToMaxHash(1.0, 1.0) // 100% sampling
	case event.Priority >= 7: // High priority events
		return hashing.ToMaxHash(0.8, 1.0) // 80% sampling
	case event.Priority >= 4: // Medium priority events
		return hashing.ToMaxHash(0.3, 1.0) // 30% sampling
	default: // Low priority events
		return hashing.ToMaxHash(0.1, 1.0) // 10% sampling
	}
}

func TestSampler_WithCustomStruct_Pointers(t *testing.T) {
	// Test data with various event types and priorities (same as struct test)
	testEvents := []*TestEvent{
		{ID: 1, EventType: "error", UserID: "user123", Timestamp: 1640995200, Priority: 10},  // Critical
		{ID: 2, EventType: "warning", UserID: "user456", Timestamp: 1640995260, Priority: 7}, // High
		{ID: 3, EventType: "info", UserID: "user789", Timestamp: 1640995320, Priority: 5},    // Medium
		{ID: 4, EventType: "debug", UserID: "user101", Timestamp: 1640995380, Priority: 2},   // Low
		{ID: 0, EventType: "", UserID: "", Timestamp: 0, Priority: 0},                        // Invalid
		{ID: 5, EventType: "trace", UserID: "user202", Timestamp: 1640995440, Priority: 1},   // Low
		nil, // Nil pointer
	}

	t.Run("basic pointer sampling", func(t *testing.T) {
		// Create sampler with custom hash function for pointers and 50% static rate
		s := NewSampler[*TestEvent](
			WithHashFunc(testEventPointerHasher),
			WithStaticRate[*TestEvent](0.5), // 50% sampling rate for all events
		)

		for i, event := range testEvents {
			shouldTake, meta := s.SampleWithMeta(event)

			if event == nil {
				// Nil pointers should have invalid hash
				assert.False(t, meta.IsHashValid, "Nil pointer should have IsHashValid=false")
				assert.Equal(t, uint32(0), meta.Hash, "Nil pointer should have Hash=0")
				assert.Equal(t, int32(0), meta.Bucket, "Nil pointer should have Bucket=0")
				// With default behavior, invalid inputs are included unless skipInvalid is set
				assert.True(t, shouldTake, "Nil pointer should be sampled by default (not skipped)")
			} else {
				// Validate metadata consistency for non-nil pointers
				assert.Equal(t, shouldTake, meta.Hash <= meta.MaxHash && meta.MaxHash > 0,
					"Sampling decision should match hash <= maxHash logic for event %d: %+v", i, event)

				if event.ID <= 0 || event.EventType == "" || event.UserID == "" {
					// Invalid events should have invalid hash
					assert.False(t, meta.IsHashValid, "Invalid event should have IsHashValid=false")
					assert.Equal(t, uint32(0), meta.Hash, "Invalid event should have Hash=0")
					assert.Equal(t, int32(0), meta.Bucket, "Invalid event should have Bucket=0")
				} else {
					// Valid events should have valid hash
					assert.True(t, meta.IsHashValid, "Valid event should have IsHashValid=true")
					assert.True(t, meta.Hash > 0, "Valid event should have Hash > 0")
					assert.True(t, meta.Bucket >= 1 && meta.Bucket <= 100, "Valid event should have Bucket in [1,100]")
				}
			}
		}
	})

	t.Run("priority-aware pointer sampling", func(t *testing.T) {
		// Create sampler with priority-aware max hash function for pointers
		s := NewSampler[*TestEvent](
			WithHashFunc(testEventPointerHasher),
			WithMaxHashFunc(priorityAwareMaxHashPointer),
			WithSkipInvalid[*TestEvent](), // Skip invalid events (including nil pointers)
		)

		expectedRates := map[int]float64{
			10: 1.0, // Critical: 100%
			7:  0.8, // High: 80%
			5:  0.3, // Medium: 30%
			2:  0.1, // Low: 10%
			1:  0.1, // Low: 10%
		}

		for i, event := range testEvents {
			shouldTake, meta := s.SampleWithMeta(event)

			if event == nil || event.ID <= 0 || event.EventType == "" || event.UserID == "" {
				// Invalid events (including nil) should be skipped
				assert.False(t, shouldTake, "Invalid/nil event should be skipped with WithSkipInvalid")
				assert.Equal(t, uint32(0), meta.MaxHash, "Invalid/nil event should have MaxHash=0")
			} else {
				// Valid events should have appropriate max hash based on priority
				expectedRate := expectedRates[event.Priority]
				expectedMaxHash := hashing.ToMaxHash(expectedRate, 1.0)
				assert.Equal(t, expectedMaxHash, meta.MaxHash,
					"Event %d with priority %d should have MaxHash for rate %.1f", i, event.Priority, expectedRate)

				// Sampling decision should be consistent with hash comparison
				expectedDecision := meta.Hash <= meta.MaxHash
				assert.Equal(t, expectedDecision, shouldTake,
					"Sampling decision should match hash <= maxHash for event %d: %+v", i, event)
			}
		}
	})

	t.Run("pointer hash consistency", func(t *testing.T) {
		s := NewSampler[*TestEvent](
			WithHashFunc(testEventPointerHasher),
			WithMaxHashFunc(priorityAwareMaxHashPointer),
		)

		testEvent := &TestEvent{
			ID: 100, EventType: "test", UserID: "testuser",
			Timestamp: 1640995500, Priority: 8,
		}

		// Sample the same event pointer multiple times
		var results []bool
		var hashes []uint32
		var buckets []int32

		for i := 0; i < 5; i++ {
			shouldTake, meta := s.SampleWithMeta(testEvent)
			results = append(results, shouldTake)
			hashes = append(hashes, meta.Hash)
			buckets = append(buckets, meta.Bucket)
		}

		// All results should be identical
		for i := 1; i < len(results); i++ {
			assert.Equal(t, results[0], results[i], "Sampling decision should be consistent")
			assert.Equal(t, hashes[0], hashes[i], "Hash should be consistent")
			assert.Equal(t, buckets[0], buckets[i], "Bucket should be consistent")
		}
	})

	t.Run("different pointer events produce different hashes", func(t *testing.T) {
		s := NewSampler[*TestEvent](
			WithHashFunc(testEventPointerHasher),
			WithStaticRate[*TestEvent](0.5),
		)

		event1 := &TestEvent{ID: 1, EventType: "error", UserID: "user1", Timestamp: 1000, Priority: 5}
		event2 := &TestEvent{ID: 2, EventType: "error", UserID: "user1", Timestamp: 1000, Priority: 5}
		event3 := &TestEvent{ID: 1, EventType: "warning", UserID: "user1", Timestamp: 1000, Priority: 5}

		_, meta1 := s.SampleWithMeta(event1)
		_, meta2 := s.SampleWithMeta(event2)
		_, meta3 := s.SampleWithMeta(event3)

		// Different events should produce different hashes
		assert.NotEqual(t, meta1.Hash, meta2.Hash, "Events with different IDs should have different hashes")
		assert.NotEqual(t, meta1.Hash, meta3.Hash, "Events with different types should have different hashes")
		assert.NotEqual(t, meta2.Hash, meta3.Hash, "All three events should have different hashes")
	})

	t.Run("nil pointer handling", func(t *testing.T) {
		s := NewSampler[*TestEvent](
			WithHashFunc(testEventPointerHasher),
			WithStaticRate[*TestEvent](0.5),
		)

		// Test nil pointer
		shouldTake1, meta1 := s.SampleWithMeta(nil)
		assert.False(t, meta1.IsHashValid, "Nil pointer should have IsHashValid=false")
		assert.Equal(t, uint32(0), meta1.Hash, "Nil pointer should have Hash=0")
		assert.Equal(t, int32(0), meta1.Bucket, "Nil pointer should have Bucket=0")
		assert.True(t, shouldTake1, "Nil pointer should be sampled by default (not skipped)")

		// Test with WithSkipInvalid
		samplerSkip := NewSampler[*TestEvent](
			WithHashFunc(testEventPointerHasher),
			WithStaticRate[*TestEvent](0.5),
			WithSkipInvalid[*TestEvent](),
		)

		shouldTake2, meta2 := samplerSkip.SampleWithMeta(nil)
		assert.False(t, meta2.IsHashValid, "Nil pointer should have IsHashValid=false")
		assert.Equal(t, uint32(0), meta2.Hash, "Nil pointer should have Hash=0")
		assert.Equal(t, int32(0), meta2.Bucket, "Nil pointer should have Bucket=0")
		assert.False(t, shouldTake2, "Nil pointer should be skipped with WithSkipInvalid")
	})

	t.Run("struct vs pointer hash equivalence", func(t *testing.T) {
		// Test that struct and pointer versions produce the same hash for equivalent data
		structSampler := NewSampler[TestEvent](
			WithHashFunc(testEventHasher),
			WithStaticRate[TestEvent](0.5),
		)

		pointerSampler := NewSampler[*TestEvent](
			WithHashFunc(testEventPointerHasher),
			WithStaticRate[*TestEvent](0.5),
		)

		testData := TestEvent{ID: 42, EventType: "test", UserID: "user42", Timestamp: 2000, Priority: 6}

		_, structMeta := structSampler.SampleWithMeta(testData)
		_, pointerMeta := pointerSampler.SampleWithMeta(&testData)

		// Struct and pointer versions should produce identical hashes for the same data
		assert.Equal(t, structMeta.Hash, pointerMeta.Hash, "Struct and pointer should produce same hash")
		assert.Equal(t, structMeta.Bucket, pointerMeta.Bucket, "Struct and pointer should produce same bucket")
		assert.Equal(t, structMeta.IsHashValid, pointerMeta.IsHashValid, "Struct and pointer should have same validity")
	})
}

func mockHash(hashValue uint32, isHashValid bool) hashing.HashFunc[string] {
	return func(_ string) (uint32, bool) {
		return hashValue, isHashValid
	}
}

func mockMaxHash(maxHash uint32) hashing.MaxHashFunc[string] {
	return func(_ string) uint32 {
		return maxHash
	}
}
