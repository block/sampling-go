package main

import (
	"fmt"
	"hash/crc32"
	"strings"
	"time"

	"github.com/block/sampling-go"
)

// Request represents an incoming request to our system
type Request struct {
	RequestId string
	Method    string
	Path      string
	UserAgent string
	Timestamp time.Time
}

// String implements the Stringer interface for nice output
func (r Request) String() string {
	return fmt.Sprintf("Request{ID:%s, %s %s, UserAgent:%s, Time:%s}",
		r.RequestId, r.Method, r.Path, r.UserAgent, r.Timestamp.Format("15:04:05"))
}

// requestHasher is a custom hash function for Request structs
// It uses the RequestId as the primary hash source for consistent sampling
func requestHasher(req Request) (uint32, bool) {
	// Don't hash requests with empty RequestId
	if req.RequestId == "" {
		return 0, false
	}

	// Use RequestId for hashing to ensure consistent sampling decisions
	// for the same request (if it's retried or duplicated)
	hash := crc32.ChecksumIEEE([]byte(req.RequestId))
	return hash, true
}

// processRequest simulates processing a request (logging, database operations, etc.)
func processRequest(req Request) {
	fmt.Printf("  PROCESSING: %s\n", req.String())
	// Simulate some processing time
	time.Sleep(10 * time.Millisecond)
}

// runRequestLimitingExample demonstrates using sampling for request rate limiting
func runRequestLimitingExample() {
	fmt.Println("Request Limiting Example: Using sampling to limit request processing to 30%")
	fmt.Println()

	// Create a sampler that only processes 30% of requests
	// This is useful for high-traffic systems where you want to:
	// - Reduce load on downstream services
	// - Sample requests for monitoring/analytics
	// - Implement gradual rollouts or A/B testing
	sampler := sampling.NewSampler[Request](
		sampling.WithHashFunc(requestHasher),
		sampling.WithStaticRate[Request](0.3), // 30% sampling rate
		sampling.WithSkipInvalid[Request](),   // Skip requests with empty RequestId
	)

	// Generate 10 test requests with different characteristics
	requests := []Request{
		{RequestId: "req-001", Method: "GET", Path: "/api/users", UserAgent: "Mozilla/5.0", Timestamp: time.Now()},
		{RequestId: "req-002", Method: "POST", Path: "/api/orders", UserAgent: "Chrome/91.0", Timestamp: time.Now()},
		{RequestId: "req-003", Method: "GET", Path: "/api/products", UserAgent: "Safari/14.0", Timestamp: time.Now()},
		{RequestId: "req-004", Method: "PUT", Path: "/api/users/123", UserAgent: "Firefox/89.0", Timestamp: time.Now()},
		{RequestId: "req-005", Method: "DELETE", Path: "/api/orders/456", UserAgent: "Edge/91.0", Timestamp: time.Now()},
		{RequestId: "req-006", Method: "GET", Path: "/api/health", UserAgent: "curl/7.68", Timestamp: time.Now()},
		{RequestId: "req-007", Method: "POST", Path: "/api/login", UserAgent: "Postman/8.0", Timestamp: time.Now()},
		{RequestId: "req-008", Method: "GET", Path: "/api/metrics", UserAgent: "Prometheus/2.0", Timestamp: time.Now()},
		{RequestId: "req-009", Method: "PATCH", Path: "/api/settings", UserAgent: "Mobile App/1.0", Timestamp: time.Now()},
		{RequestId: "req-010", Method: "GET", Path: "/api/status", UserAgent: "Load Balancer/1.0", Timestamp: time.Now()},
	}

	fmt.Printf("Processing %d incoming requests with 30%% sampling rate.\n", len(requests))
	fmt.Println(strings.Repeat("=", 80))

	var processedCount int
	var droppedCount int

	// Process each request through the sampler
	for i, req := range requests {
		shouldProcess, meta := sampler.SampleWithMeta(req)

		fmt.Printf("Request %2d: %s\n", i+1, req.RequestId)
		fmt.Printf("  Hash: %10d | MaxHash: %10d | Bucket: %2d | Valid: %t\n",
			meta.Hash, meta.MaxHash, meta.Bucket, meta.IsHashValid)

		if shouldProcess {
			fmt.Printf("  ✅ ACCEPTED - Processing request\n")
			processRequest(req)
			processedCount++
		} else {
			fmt.Printf("  ❌ DROPPED - Request ignored to limit load\n")
			droppedCount++
		}
		fmt.Println()
	}

	// Summary statistics
	fmt.Println(strings.Repeat("=", 80))
	fmt.Printf("SUMMARY:\n")
	fmt.Printf("Total Requests: %d\n", len(requests))
	fmt.Printf("Processed:      %d (%.1f%%)\n", processedCount, float64(processedCount)/float64(len(requests))*100)
	fmt.Printf("Dropped:        %d (%.1f%%)\n", droppedCount, float64(droppedCount)/float64(len(requests))*100)
	fmt.Printf("Target Rate:    30.0%%\n")

	fmt.Println("\nKey Benefits of Sampling for Request Limiting:")
	fmt.Println("✓ Deterministic: Same RequestId always gets same decision")
	fmt.Println("✓ Distributed: Works across multiple server instances")
	fmt.Println("✓ No State: No need for shared counters or rate limit storage")
	fmt.Println("✓ Fair: Evenly distributed across different request types")
	fmt.Println("✓ Configurable: Easy to adjust sampling rate")

	// Show how different RequestIds distribute across buckets
	fmt.Println("\nBucket Distribution: How requests spread across hash buckets")
	fmt.Println(strings.Repeat("-", 60))

	bucketCounts := make(map[int32]int)
	for _, req := range requests {
		_, meta := sampler.SampleWithMeta(req)
		if meta.IsHashValid {
			bucketCounts[meta.Bucket]++
		}
	}

	fmt.Printf("Requests distributed across %d different buckets (out of 100 possible)\n", len(bucketCounts))
	for bucket, count := range bucketCounts {
		fmt.Printf("  Bucket %2d: %d request(s)\n", bucket, count)
	}
	fmt.Println("Good distribution indicates effective hash function")
}
