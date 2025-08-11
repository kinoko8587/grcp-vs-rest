package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/chenpinjung/go-grpc-rest-bench/api/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// Test Ping
	fmt.Println("=== Testing Ping API ===")
	fmt.Println("Testing REST Ping...")
	testRESTPing()
	fmt.Println("\nTesting gRPC Ping...")
	testGRPCPing()

	// Test Echo
	fmt.Println("\n=== Testing Echo API ===")
	fmt.Println("Testing REST Echo...")
	testRESTEcho()
	fmt.Println("\nTesting gRPC Echo...")
	testGRPCEcho()
}

func testRESTPing() {
	start := time.Now()
	resp, err := http.Get("http://localhost:8080/v1/ping")
	if err != nil {
		log.Printf("REST error: %v", err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("REST read error: %v", err)
		return
	}

	var pingResp struct {
		Timestamp int64  `json:"timestamp"`
		Message   string `json:"message"`
	}
	if err := json.Unmarshal(body, &pingResp); err != nil {
		log.Printf("REST unmarshal error: %v", err)
		return
	}

	elapsed := time.Since(start)
	fmt.Printf("REST Response: %s (took %v)\n", pingResp.Message, elapsed)
}

func testGRPCPing() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Printf("gRPC dial error: %v", err)
		return
	}
	defer conn.Close()

	client := bench.NewBenchServiceClient(conn)

	start := time.Now()
	resp, err := client.Ping(context.Background(), &bench.PingRequest{
		Timestamp: time.Now().UnixNano(),
	})
	if err != nil {
		log.Printf("gRPC error: %v", err)
		return
	}

	elapsed := time.Since(start)
	fmt.Printf("gRPC Response: %s (took %v)\n", resp.Message, elapsed)
}

func testRESTEcho() {
	echoData := map[string]interface{}{
		"message": "Hello, Echo World!",
		"number":  42,
		"items":   []string{"item1", "item2", "item3"},
	}

	jsonData, err := json.Marshal(echoData)
	if err != nil {
		log.Printf("REST marshal error: %v", err)
		return
	}

	start := time.Now()
	resp, err := http.Post("http://localhost:8080/v1/echo", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("REST error: %v", err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("REST read error: %v", err)
		return
	}

	var echoResp map[string]interface{}
	if err := json.Unmarshal(body, &echoResp); err != nil {
		log.Printf("REST unmarshal error: %v", err)
		return
	}

	elapsed := time.Since(start)
	fmt.Printf("REST Echo Response: %v (took %v)\n", echoResp["message"], elapsed)
}

func testGRPCEcho() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Printf("gRPC dial error: %v", err)
		return
	}
	defer conn.Close()

	client := bench.NewBenchServiceClient(conn)

	start := time.Now()
	resp, err := client.Echo(context.Background(), &bench.EchoRequest{
		Message: "Hello, Echo World!",
		Number:  42,
		Items:   []string{"item1", "item2", "item3"},
	})
	if err != nil {
		log.Printf("gRPC error: %v", err)
		return
	}

	elapsed := time.Since(start)
	fmt.Printf("gRPC Echo Response: %s (took %v)\n", resp.Message, elapsed)
}