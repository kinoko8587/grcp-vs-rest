package bench

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/chenpinjung/go-grpc-rest-bench/api/proto"
	"github.com/chenpinjung/go-grpc-rest-bench/internal/app"
)

type BulkPayload struct {
	Data      []byte `json:"-"`      // Raw binary data
	DataB64   string `json:"data"`   // Base64 encoded for REST
	Count     int32  `json:"count"`
	Operation string `json:"operation"`
}

// Different payload sizes for testing
const (
	SmallPayloadSize  = 2 * 1024      // 2KB
	MediumPayloadSize = 10 * 1024     // 10KB 
	LargePayloadSize  = 100 * 1024    // 100KB
	XLargePayloadSize = 500 * 1024    // 500KB
)

func (b *Benchmarker) BenchmarkBulkData(iterations, warmup int) ([]Result, error) {
	results := make([]Result, 0, 8) // 4 payload sizes x 2 protocols

	// Test with different payload sizes
	testCases := []struct {
		name string
		size int
	}{
		{"Small", SmallPayloadSize},   // 2KB
		{"Medium", MediumPayloadSize}, // 10KB
		{"Large", LargePayloadSize},   // 100KB
		{"XLarge", XLargePayloadSize}, // 500KB
	}

	for _, testCase := range testCases {
		fmt.Printf("=== Testing %s Payload (%d bytes) ===\n", testCase.name, testCase.size)
		
		// Create test payload
		payload := BulkPayload{
			Data:      app.GenerateTestData(testCase.size),
			Count:     5,
			Operation: "process",
		}
		payload.DataB64 = base64.StdEncoding.EncodeToString(payload.Data)

		// Warmup
		fmt.Printf("Warming up %s bulk processing with %d iterations...\n", testCase.name, warmup)
		for i := 0; i < warmup; i++ {
			b.processBulkREST(payload)
			b.processBulkGRPC(payload)
		}

		// Benchmark REST
		fmt.Printf("Benchmarking REST %s Bulk with %d iterations...\n", testCase.name, iterations)
		restResult, err := b.benchmarkBulkREST(iterations, payload, testCase.name)
		if err != nil {
			return nil, fmt.Errorf("REST %s bulk benchmark failed: %w", testCase.name, err)
		}
		results = append(results, restResult)

		// Benchmark gRPC
		fmt.Printf("Benchmarking gRPC %s Bulk with %d iterations...\n", testCase.name, iterations)
		grpcResult, err := b.benchmarkBulkGRPC(iterations, payload, testCase.name)
		if err != nil {
			return nil, fmt.Errorf("gRPC %s bulk benchmark failed: %w", testCase.name, err)
		}
		results = append(results, grpcResult)

		fmt.Printf("Completed %s payload benchmark\n\n", testCase.name)
	}

	return results, nil
}

func (b *Benchmarker) benchmarkBulkREST(iterations int, payload BulkPayload, sizeName string) (Result, error) {
	latencies := make([]time.Duration, 0, iterations)
	start := time.Now()

	for i := 0; i < iterations; i++ {
		iterStart := time.Now()
		if err := b.processBulkREST(payload); err != nil {
			return Result{}, err
		}
		latencies = append(latencies, time.Since(iterStart))
	}

	totalTime := time.Since(start)
	return b.calculateResult("REST", fmt.Sprintf("Bulk%s", sizeName), iterations, totalTime, latencies), nil
}

func (b *Benchmarker) benchmarkBulkGRPC(iterations int, payload BulkPayload, sizeName string) (Result, error) {
	latencies := make([]time.Duration, 0, iterations)
	start := time.Now()

	for i := 0; i < iterations; i++ {
		iterStart := time.Now()
		if err := b.processBulkGRPC(payload); err != nil {
			return Result{}, err
		}
		latencies = append(latencies, time.Since(iterStart))
	}

	totalTime := time.Since(start)
	return b.calculateResult("gRPC", fmt.Sprintf("Bulk%s", sizeName), iterations, totalTime, latencies), nil
}

func (b *Benchmarker) processBulkREST(payload BulkPayload) error {
	restPayload := struct {
		Data      string `json:"data"`
		Count     int32  `json:"count"`
		Operation string `json:"operation"`
	}{
		Data:      payload.DataB64,
		Count:     payload.Count,
		Operation: payload.Operation,
	}

	jsonData, err := json.Marshal(restPayload)
	if err != nil {
		return err
	}

	resp, err := http.Post(b.restURL+"/v1/bulk", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	// Read the entire response to ensure complete request
	_, err = io.ReadAll(resp.Body)
	return err
}

func (b *Benchmarker) processBulkGRPC(payload BulkPayload) error {
	_, err := b.grpcClient.ProcessBulk(context.Background(), &bench.BulkRequest{
		Data:      payload.Data,
		Count:     payload.Count,
		Operation: payload.Operation,
	})
	return err
}

// Helper function to get payload size name for a given size
func getPayloadSizeName(size int) string {
	switch size {
	case SmallPayloadSize:
		return "Small"
	case MediumPayloadSize:
		return "Medium"
	case LargePayloadSize:
		return "Large"
	case XLargePayloadSize:
		return "XLarge"
	default:
		return fmt.Sprintf("%dB", size)
	}
}

// CreateBulkTestPayload creates a test payload of the specified size
func CreateBulkTestPayload(size int, count int32, operation string) BulkPayload {
	data := app.GenerateTestData(size)
	return BulkPayload{
		Data:      data,
		DataB64:   base64.StdEncoding.EncodeToString(data),
		Count:     count,
		Operation: operation,
	}
}