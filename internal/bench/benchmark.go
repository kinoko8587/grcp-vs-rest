package bench

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"time"

	"github.com/chenpinjung/go-grpc-rest-bench/api/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Result struct {
	Method      string
	Operation   string
	Iterations  int
	TotalTime   time.Duration
	MinLatency  time.Duration
	MaxLatency  time.Duration
	AvgLatency  time.Duration
	P50Latency  time.Duration
	P90Latency  time.Duration
	P99Latency  time.Duration
	Throughput  float64 // requests per second
}

type EchoPayload struct {
	Message string   `json:"message"`
	Number  int32    `json:"number"`
	Items   []string `json:"items"`
}

type Benchmarker struct {
	restURL          string
	grpcAddr         string
	grpcClient       bench.BenchServiceClient
	grpcConn         *grpc.ClientConn
	createdItemsREST []string
	createdItemsGRPC []string
}

func NewBenchmarker(restURL, grpcAddr string) (*Benchmarker, error) {
	conn, err := grpc.Dial(grpcAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to gRPC server: %w", err)
	}

	return &Benchmarker{
		restURL:    restURL,
		grpcAddr:   grpcAddr,
		grpcConn:   conn,
		grpcClient: bench.NewBenchServiceClient(conn),
	}, nil
}

func (b *Benchmarker) Close() {
	if b.grpcConn != nil {
		b.grpcConn.Close()
	}
}

func (b *Benchmarker) BenchmarkPing(iterations, warmup int) ([]Result, error) {
	results := make([]Result, 0, 2)

	// Warmup
	fmt.Printf("Warming up with %d iterations...\n", warmup)
	for i := 0; i < warmup; i++ {
		b.pingREST()
		b.pingGRPC()
	}

	// Benchmark REST
	fmt.Printf("Benchmarking REST Ping with %d iterations...\n", iterations)
	restResult, err := b.benchmarkRESTping(iterations)
	if err != nil {
		return nil, fmt.Errorf("REST benchmark failed: %w", err)
	}
	results = append(results, restResult)

	// Benchmark gRPC
	fmt.Printf("Benchmarking gRPC Ping with %d iterations...\n", iterations)
	grpcResult, err := b.benchmarkGRPCping(iterations)
	if err != nil {
		return nil, fmt.Errorf("gRPC benchmark failed: %w", err)
	}
	results = append(results, grpcResult)

	return results, nil
}

func (b *Benchmarker) BenchmarkEcho(iterations, warmup int) ([]Result, error) {
	results := make([]Result, 0, 2)

	// Create test data
	testData := EchoPayload{
		Message: "Hello, benchmark world!",
		Number:  42,
		Items:   []string{"item1", "item2", "item3", "item4", "item5"},
	}

	// Warmup
	fmt.Printf("Warming up Echo with %d iterations...\n", warmup)
	for i := 0; i < warmup; i++ {
		b.echoREST(testData)
		b.echoGRPC(testData)
	}

	// Benchmark REST
	fmt.Printf("Benchmarking REST Echo with %d iterations...\n", iterations)
	restResult, err := b.benchmarkRESTecho(iterations, testData)
	if err != nil {
		return nil, fmt.Errorf("REST echo benchmark failed: %w", err)
	}
	results = append(results, restResult)

	// Benchmark gRPC
	fmt.Printf("Benchmarking gRPC Echo with %d iterations...\n", iterations)
	grpcResult, err := b.benchmarkGRPCecho(iterations, testData)
	if err != nil {
		return nil, fmt.Errorf("gRPC echo benchmark failed: %w", err)
	}
	results = append(results, grpcResult)

	return results, nil
}

func (b *Benchmarker) benchmarkRESTping(iterations int) (Result, error) {
	latencies := make([]time.Duration, 0, iterations)
	start := time.Now()

	for i := 0; i < iterations; i++ {
		iterStart := time.Now()
		if err := b.pingREST(); err != nil {
			return Result{}, err
		}
		latencies = append(latencies, time.Since(iterStart))
	}

	totalTime := time.Since(start)
	return b.calculateResult("REST", "Ping", iterations, totalTime, latencies), nil
}

func (b *Benchmarker) benchmarkGRPCping(iterations int) (Result, error) {
	latencies := make([]time.Duration, 0, iterations)
	start := time.Now()

	for i := 0; i < iterations; i++ {
		iterStart := time.Now()
		if err := b.pingGRPC(); err != nil {
			return Result{}, err
		}
		latencies = append(latencies, time.Since(iterStart))
	}

	totalTime := time.Since(start)
	return b.calculateResult("gRPC", "Ping", iterations, totalTime, latencies), nil
}

func (b *Benchmarker) benchmarkRESTecho(iterations int, data EchoPayload) (Result, error) {
	latencies := make([]time.Duration, 0, iterations)
	start := time.Now()

	for i := 0; i < iterations; i++ {
		iterStart := time.Now()
		if err := b.echoREST(data); err != nil {
			return Result{}, err
		}
		latencies = append(latencies, time.Since(iterStart))
	}

	totalTime := time.Since(start)
	return b.calculateResult("REST", "Echo", iterations, totalTime, latencies), nil
}

func (b *Benchmarker) benchmarkGRPCecho(iterations int, data EchoPayload) (Result, error) {
	latencies := make([]time.Duration, 0, iterations)
	start := time.Now()

	for i := 0; i < iterations; i++ {
		iterStart := time.Now()
		if err := b.echoGRPC(data); err != nil {
			return Result{}, err
		}
		latencies = append(latencies, time.Since(iterStart))
	}

	totalTime := time.Since(start)
	return b.calculateResult("gRPC", "Echo", iterations, totalTime, latencies), nil
}

func (b *Benchmarker) pingREST() error {
	resp, err := http.Get(b.restURL + "/v1/ping")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	// Read the entire response to ensure complete request
	_, err = io.ReadAll(resp.Body)
	return err
}

func (b *Benchmarker) pingGRPC() error {
	_, err := b.grpcClient.Ping(context.Background(), &bench.PingRequest{
		Timestamp: time.Now().UnixNano(),
	})
	return err
}

func (b *Benchmarker) echoREST(data EchoPayload) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}

	resp, err := http.Post(b.restURL+"/v1/echo", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Read the entire response to ensure complete request
	_, err = io.ReadAll(resp.Body)
	return err
}

func (b *Benchmarker) echoGRPC(data EchoPayload) error {
	_, err := b.grpcClient.Echo(context.Background(), &bench.EchoRequest{
		Message: data.Message,
		Number:  data.Number,
		Items:   data.Items,
	})
	return err
}

func (b *Benchmarker) calculateResult(method, operation string, iterations int, totalTime time.Duration, latencies []time.Duration) Result {
	sort.Slice(latencies, func(i, j int) bool {
		return latencies[i] < latencies[j]
	})

	var sum time.Duration
	min := latencies[0]
	max := latencies[0]

	for _, l := range latencies {
		sum += l
		if l < min {
			min = l
		}
		if l > max {
			max = l
		}
	}

	return Result{
		Method:     method,
		Operation:  operation,
		Iterations: iterations,
		TotalTime:  totalTime,
		MinLatency: min,
		MaxLatency: max,
		AvgLatency: sum / time.Duration(iterations),
		P50Latency: latencies[len(latencies)*50/100],
		P90Latency: latencies[len(latencies)*90/100],
		P99Latency: latencies[len(latencies)*99/100],
		Throughput: float64(iterations) / totalTime.Seconds(),
	}
}

func (r Result) String() string {
	return fmt.Sprintf(
		"%s %s:\n"+
			"  Iterations: %d\n"+
			"  Total Time: %v\n"+
			"  Throughput: %.2f req/s\n"+
			"  Latencies:\n"+
			"    Min: %v\n"+
			"    Avg: %v\n"+
			"    P50: %v\n"+
			"    P90: %v\n"+
			"    P99: %v\n"+
			"    Max: %v\n",
		r.Method, r.Operation,
		r.Iterations,
		r.TotalTime,
		r.Throughput,
		r.MinLatency,
		r.AvgLatency,
		r.P50Latency,
		r.P90Latency,
		r.P99Latency,
		r.MaxLatency,
	)
}

func (r Result) ToJSON() ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}