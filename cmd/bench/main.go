package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/chenpinjung/go-grpc-rest-bench/internal/bench"
)

func main() {
	var (
		iterations = flag.Int("iterations", 1000, "Number of iterations per benchmark")
		warmup     = flag.Int("warmup", 100, "Number of warmup iterations")
		restURL    = flag.String("rest-url", "http://localhost:8080", "REST API base URL")
		grpcAddr   = flag.String("grpc-addr", "localhost:50051", "gRPC server address")
		output     = flag.String("output", "results", "Output directory for results")
	)
	flag.Parse()

	// Create output directory
	if err := os.MkdirAll(*output, 0755); err != nil {
		log.Fatalf("Failed to create output directory: %v", err)
	}

	// Initialize benchmarker
	benchmarker, err := bench.NewBenchmarker(*restURL, *grpcAddr)
	if err != nil {
		log.Fatalf("Failed to initialize benchmarker: %v", err)
	}
	defer benchmarker.Close()

	// Run benchmarks
	fmt.Println("Starting benchmark suite...")
	fmt.Printf("Iterations: %d, Warmup: %d\n\n", *iterations, *warmup)

	var allResults []bench.Result

	// Run Ping benchmark
	fmt.Println("=== PING BENCHMARK ===")
	pingResults, err := benchmarker.BenchmarkPing(*iterations, *warmup)
	if err != nil {
		log.Fatalf("Ping benchmark failed: %v", err)
	}
	allResults = append(allResults, pingResults...)

	fmt.Println()

	// Run Echo benchmark
	fmt.Println("=== ECHO BENCHMARK ===")
	echoResults, err := benchmarker.BenchmarkEcho(*iterations, *warmup)
	if err != nil {
		log.Fatalf("Echo benchmark failed: %v", err)
	}
	allResults = append(allResults, echoResults...)

	fmt.Println()

	// Run CRUD benchmark
	fmt.Println("=== CRUD BENCHMARK ===")
	crudResults, err := benchmarker.BenchmarkItemCRUD(*iterations, *warmup)
	if err != nil {
		log.Fatalf("CRUD benchmark failed: %v", err)
	}
	allResults = append(allResults, crudResults...)

	fmt.Println()

	// Run Bulk Data benchmark
	fmt.Println("=== BULK DATA BENCHMARK ===")
	bulkResults, err := benchmarker.BenchmarkBulkData(*iterations, *warmup)
	if err != nil {
		log.Fatalf("Bulk data benchmark failed: %v", err)
	}
	allResults = append(allResults, bulkResults...)

	// Print results to console
	fmt.Println("\n=== BENCHMARK RESULTS ===")
	for _, result := range allResults {
		fmt.Println(result)
	}

	// Save results to file
	timestamp := time.Now().Format("20060102-150405")
	filename := filepath.Join(*output, fmt.Sprintf("benchmark-%s.json", timestamp))
	
	resultData := map[string]interface{}{
		"timestamp":  time.Now().Format(time.RFC3339),
		"iterations": *iterations,
		"warmup":     *warmup,
		"results":    allResults,
	}

	data, err := json.MarshalIndent(resultData, "", "  ")
	if err != nil {
		log.Fatalf("Failed to marshal results: %v", err)
	}

	if err := os.WriteFile(filename, data, 0644); err != nil {
		log.Fatalf("Failed to write results: %v", err)
	}

	fmt.Printf("\nResults saved to: %s\n", filename)

	// Create summary file
	summaryFile := filepath.Join(*output, "latest-summary.txt")
	summary := generateSummary(allResults)
	if err := os.WriteFile(summaryFile, []byte(summary), 0644); err != nil {
		log.Printf("Failed to write summary: %v", err)
	}
}

func generateSummary(results []bench.Result) string {
	summary := "BENCHMARK SUMMARY\n"
	summary += "================\n\n"
	
	// Group results by operation
	operations := make(map[string][]bench.Result)
	for _, r := range results {
		operations[r.Operation] = append(operations[r.Operation], r)
	}

	// Print results for each operation
	for op, opResults := range operations {
		summary += fmt.Sprintf("=== %s ===\n", op)
		for _, r := range opResults {
			summary += fmt.Sprintf("%s Performance:\n", r.Method)
			summary += fmt.Sprintf("  Throughput: %.2f req/s\n", r.Throughput)
			summary += fmt.Sprintf("  Avg Latency: %v\n", r.AvgLatency)
			summary += fmt.Sprintf("  P99 Latency: %v\n", r.P99Latency)
		}

		// Calculate comparison for this operation
		if len(opResults) >= 2 {
			var restResult, grpcResult bench.Result
			for _, r := range opResults {
				if r.Method == "REST" {
					restResult = r
				} else if r.Method == "gRPC" {
					grpcResult = r
				}
			}
			
			throughputRatio := grpcResult.Throughput / restResult.Throughput
			latencyRatio := float64(restResult.AvgLatency) / float64(grpcResult.AvgLatency)
			
			summary += fmt.Sprintf("\n%s Comparison:\n", op)
			summary += fmt.Sprintf("  gRPC is %.2fx faster in throughput\n", throughputRatio)
			summary += fmt.Sprintf("  gRPC has %.2fx lower average latency\n\n", latencyRatio)
		}
	}

	return summary
}