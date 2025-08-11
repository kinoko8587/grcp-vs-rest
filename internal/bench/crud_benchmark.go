package bench

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/chenpinjung/go-grpc-rest-bench/api/proto"
)

type CreateItemPayload struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
}

func (b *Benchmarker) BenchmarkItemCRUD(iterations, warmup int) ([]Result, error) {
	results := make([]Result, 0, 4) // Create and Get operations for both protocols

	// Create test data
	testItems := []CreateItemPayload{
		{
			Name:        "Test Product 1",
			Description: "A high-quality test product for benchmarking",
			Price:       99.99,
		},
		{
			Name:        "Test Product 2", 
			Description: "Another excellent test product with detailed description",
			Price:       149.99,
		},
		{
			Name:        "Test Product 3",
			Description: "Premium test product for performance evaluation", 
			Price:       249.99,
		},
	}

	// Warmup - Create some items for Get operations
	fmt.Printf("Warming up CRUD with %d iterations...\n", warmup)
	createdItemsREST := make([]string, 0, 10)
	createdItemsGRPC := make([]string, 0, 10)
	
	for i := 0; i < 10; i++ { // Create 10 items for Get benchmarks
		if restID, err := b.createItemREST(testItems[i%len(testItems)]); err == nil && restID != "" {
			createdItemsREST = append(createdItemsREST, restID)
		}
		if grpcID, err := b.createItemGRPC(testItems[i%len(testItems)]); err == nil && grpcID != "" {
			createdItemsGRPC = append(createdItemsGRPC, grpcID)
		}
	}

	// Store created items for Get benchmarks
	b.createdItemsREST = createdItemsREST
	b.createdItemsGRPC = createdItemsGRPC

	// Benchmark Create
	fmt.Printf("Benchmarking Create Item with %d iterations...\n", iterations)
	createResults, err := b.benchmarkCreateItem(iterations, testItems)
	if err != nil {
		return nil, fmt.Errorf("create item benchmark failed: %w", err)
	}
	results = append(results, createResults...)

	// Benchmark Get (using items created during warmup)
	if len(createdItemsREST) > 0 && len(createdItemsGRPC) > 0 {
		fmt.Printf("Benchmarking Get Item with %d iterations...\n", iterations)
		getResults, err := b.benchmarkGetItem(iterations)
		if err != nil {
			return nil, fmt.Errorf("get item benchmark failed: %w", err)
		}
		results = append(results, getResults...)
	}

	return results, nil
}

func (b *Benchmarker) benchmarkCreateItem(iterations int, testItems []CreateItemPayload) ([]Result, error) {
	results := make([]Result, 0, 2)

	// Benchmark REST Create
	restLatencies := make([]time.Duration, 0, iterations)
	start := time.Now()

	for i := 0; i < iterations; i++ {
		iterStart := time.Now()
		if _, err := b.createItemREST(testItems[i%len(testItems)]); err != nil {
			return nil, err
		}
		restLatencies = append(restLatencies, time.Since(iterStart))
	}

	restTotalTime := time.Since(start)
	restResult := b.calculateResult("REST", "CreateItem", iterations, restTotalTime, restLatencies)
	results = append(results, restResult)

	// Benchmark gRPC Create
	grpcLatencies := make([]time.Duration, 0, iterations)
	start = time.Now()

	for i := 0; i < iterations; i++ {
		iterStart := time.Now()
		if _, err := b.createItemGRPC(testItems[i%len(testItems)]); err != nil {
			return nil, err
		}
		grpcLatencies = append(grpcLatencies, time.Since(iterStart))
	}

	grpcTotalTime := time.Since(start)
	grpcResult := b.calculateResult("gRPC", "CreateItem", iterations, grpcTotalTime, grpcLatencies)
	results = append(results, grpcResult)

	return results, nil
}

func (b *Benchmarker) benchmarkGetItem(iterations int) ([]Result, error) {
	results := make([]Result, 0, 2)

	// Benchmark REST Get
	if len(b.createdItemsREST) > 0 {
		restLatencies := make([]time.Duration, 0, iterations)
		start := time.Now()

		for i := 0; i < iterations; i++ {
			itemID := b.createdItemsREST[i%len(b.createdItemsREST)]
			iterStart := time.Now()
			if err := b.getItemREST(itemID); err != nil {
				return nil, err
			}
			restLatencies = append(restLatencies, time.Since(iterStart))
		}

		restTotalTime := time.Since(start)
		restResult := b.calculateResult("REST", "GetItem", iterations, restTotalTime, restLatencies)
		results = append(results, restResult)
	}

	// Benchmark gRPC Get
	if len(b.createdItemsGRPC) > 0 {
		grpcLatencies := make([]time.Duration, 0, iterations)
		start := time.Now()

		for i := 0; i < iterations; i++ {
			itemID := b.createdItemsGRPC[i%len(b.createdItemsGRPC)]
			iterStart := time.Now()
			if err := b.getItemGRPC(itemID); err != nil {
				return nil, err
			}
			grpcLatencies = append(grpcLatencies, time.Since(iterStart))
		}

		grpcTotalTime := time.Since(start)
		grpcResult := b.calculateResult("gRPC", "GetItem", iterations, grpcTotalTime, grpcLatencies)
		results = append(results, grpcResult)
	}

	return results, nil
}

// CRUD operation methods
func (b *Benchmarker) createItemREST(item CreateItemPayload) (string, error) {
	jsonData, err := json.Marshal(item)
	if err != nil {
		return "", err
	}

	resp, err := http.Post(b.restURL+"/v1/items", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var createdItem struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(body, &createdItem); err != nil {
		return "", err
	}

	return createdItem.ID, nil
}

func (b *Benchmarker) createItemGRPC(item CreateItemPayload) (string, error) {
	resp, err := b.grpcClient.CreateItem(context.Background(), &bench.CreateItemRequest{
		Name:        item.Name,
		Description: item.Description,
		Price:       item.Price,
	})
	if err != nil {
		return "", err
	}

	return resp.Id, nil
}

func (b *Benchmarker) getItemREST(id string) error {
	resp, err := http.Get(b.restURL + "/v1/items/" + id)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Read the entire response to ensure complete request
	_, err = io.ReadAll(resp.Body)
	return err
}

func (b *Benchmarker) getItemGRPC(id string) error {
	_, err := b.grpcClient.GetItem(context.Background(), &bench.GetItemRequest{
		Id: id,
	})
	return err
}

func (b *Benchmarker) updateItemREST(id string, item CreateItemPayload) error {
	jsonData, err := json.Marshal(item)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPut, b.restURL+"/v1/items/"+id, bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Read the entire response to ensure complete request
	_, err = io.ReadAll(resp.Body)
	return err
}

func (b *Benchmarker) updateItemGRPC(id string, item CreateItemPayload) error {
	_, err := b.grpcClient.UpdateItem(context.Background(), &bench.UpdateItemRequest{
		Id:          id,
		Name:        item.Name,
		Description: item.Description,
		Price:       item.Price,
	})
	return err
}

func (b *Benchmarker) deleteItemREST(id string) error {
	req, err := http.NewRequest(http.MethodDelete, b.restURL+"/v1/items/"+id, nil)
	if err != nil {
		return err
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return nil
}

func (b *Benchmarker) deleteItemGRPC(id string) error {
	_, err := b.grpcClient.DeleteItem(context.Background(), &bench.DeleteItemRequest{
		Id: id,
	})
	return err
}

func (b *Benchmarker) listItemsREST() error {
	resp, err := http.Get(b.restURL + "/v1/items?page=1&page_size=10")
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Read the entire response to ensure complete request
	_, err = io.ReadAll(resp.Body)
	return err
}

func (b *Benchmarker) listItemsGRPC() error {
	_, err := b.grpcClient.ListItems(context.Background(), &bench.ListItemsRequest{
		Page:     1,
		PageSize: 10,
	})
	return err
}