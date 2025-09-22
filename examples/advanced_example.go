package main

import (
	"fmt"
	"hash/crc32"
	"strings"

	"github.com/block/sampling-go"
	"github.com/block/sampling-go/hashing"
)

// User represents a user in our system with various attributes
type User struct {
	ID       int
	Username string
	Email    string
	Premium  bool
}

// String implements the Stringer interface for nice output
func (u User) String() string {
	return fmt.Sprintf(
		"User{%d,%s,%s,%t}",
		u.ID, u.Username, u.Email, u.Premium,
	)
}

// userHasher is a custom hash function for User structs
// It combines multiple fields to create a comprehensive hash
func userHasher(user User) (uint32, bool) {
	// Don't hash users with invalid data
	if user.ID <= 0 || user.Username == "" {
		return 0, false
	}

	// Create a composite string from user data
	composite := fmt.Sprintf("%d:%s:%s:%t", user.ID, user.Username, user.Email, user.Premium)

	// Use CRC32 to hash the composite string
	hash := crc32.ChecksumIEEE([]byte(composite))
	return hash, true
}

// premiumAwareMaxHash gives different sampling rates based on user type
func premiumAwareMaxHash(user User) uint32 {
	if user.ID <= 0 || user.Username == "" {
		return 0 // Don't sample invalid users
	}

	if user.Premium {
		// Higher sampling rate for premium users (80%)
		return hashing.ToMaxHash(0.8, 1.0)
	}

	// Lower sampling rate for regular users (20%)
	return hashing.ToMaxHash(0.2, 1.0)
}

// runAdvancedExample demonstrates advanced usage with custom structs,
// custom hash functions, and business logic integration.
func runAdvancedExample() {
	fmt.Println("Advanced Example: Custom User struct with business logic (rate: 50%)")
	fmt.Println()

	// Test data with various user types
	users := []User{
		{ID: 1, Username: "alice", Email: "alice@example.com", Premium: false},
		{ID: 2, Username: "bob", Email: "bob@example.com", Premium: true},
		{ID: 3, Username: "charlie", Email: "charlie@example.com", Premium: false},
		{ID: 4, Username: "diana", Email: "diana@premium.com", Premium: true},
		{ID: 0, Username: "", Email: "", Premium: false}, // Invalid user
		{ID: 5, Username: "eve", Email: "eve@example.com", Premium: false},
	}

	// Example 1: Basic custom struct sampling
	fmt.Println("Example 1: Basic sampling with custom hash function")
	basicSampler := sampling.NewSampler[User](
		sampling.WithHashFunc(userHasher),
		sampling.WithStaticRate[User](0.5), // 50% sampling rate for all users
	)

	fmt.Println("User                                          | Take  | Valid | Hash       | Bucket")
	fmt.Println(strings.Repeat("-", 85))
	for _, user := range users {
		shouldTake, meta := basicSampler.SampleWithMeta(user)
		fmt.Printf(
			"%-45s | %-5t | %-5t | %10d | %6d\n",
			user.String(), shouldTake, meta.IsHashValid, meta.Hash, meta.Bucket,
		)
	}

	// Example 2: Premium-aware sampling
	fmt.Println("\nExample 2: Premium-aware sampling (Premium: 80%, Regular: 20%)")
	premiumSampler := sampling.NewSampler[User](
		sampling.WithHashFunc(userHasher),
		sampling.WithMaxHashFunc(premiumAwareMaxHash),
		sampling.WithSkipInvalid[User](), // Skip invalid users
	)

	fmt.Println("User                                          | Type    | Rate | Take  | Hash       | MaxHash    | Bucket")
	fmt.Println(strings.Repeat("-", 105))
	for _, user := range users {
		shouldTake, meta := premiumSampler.SampleWithMeta(user)
		userType := "Regular"
		rate := "20%"
		if user.Premium {
			userType = "Premium"
			rate = "80%"
		}
		if user.ID <= 0 || user.Username == "" {
			userType = "Invalid"
			rate = "0%"
		}

		fmt.Printf("%-45s | %-7s | %-4s | %-5t | %10d | %10d | %6d\n",
			user.String(), userType, rate, shouldTake, meta.Hash, meta.MaxHash, meta.Bucket)
	}

	// Example 3: Demonstrating hash consistency
	fmt.Println("\nExample 3: Hash consistency verification")
	fmt.Println("The same user should always produce the same hash and sampling decision")

	testUser := User{ID: 100, Username: "test_user", Email: "test@example.com", Premium: true}

	fmt.Println("Running the same user through sampling 5 times:")
	fmt.Println("Iteration | Take  | Hash       | MaxHash    | Bucket")
	fmt.Println(strings.Repeat("-", 50))

	for i := 1; i <= 5; i++ {
		shouldTake, meta := premiumSampler.SampleWithMeta(testUser)
		fmt.Printf("%-9d | %-5t | %10d | %10d | %6d\n",
			i, shouldTake, meta.Hash, meta.MaxHash, meta.Bucket)
	}

	// Example 4: Performance considerations
	fmt.Println("\nExample 4: Performance comparison")
	fmt.Println("Comparing Sample() vs SampleWithMeta() performance characteristics")

	performanceUser := User{ID: 999, Username: "perf_test", Email: "perf@example.com", Premium: false}

	// Using Sample() - faster, no metadata
	result1 := basicSampler.Sample(performanceUser)
	fmt.Printf("Sample() result: %t (faster, no metadata)\n", result1)

	// Using SampleWithMeta() - slower, with metadata
	result2, meta := basicSampler.SampleWithMeta(performanceUser)
	fmt.Printf("SampleWithMeta() result: %t (slower, includes metadata)\n", result2)
	fmt.Printf("  Metadata: Hash=%d, MaxHash=%d, Bucket=%d, Valid=%t\n",
		meta.Hash, meta.MaxHash, meta.Bucket, meta.IsHashValid)

	fmt.Println("\nAdvanced usage patterns:")
	fmt.Println("✓ Custom structs with multiple fields")
	fmt.Println("✓ Business logic integration (premium vs regular users)")
	fmt.Println("✓ Custom hash functions combining multiple data sources")
	fmt.Println("✓ Dynamic sampling rates based on user attributes")
	fmt.Println("✓ Input validation and error handling")
	fmt.Println("✓ Performance optimization with Sample() vs SampleWithMeta()")
}
