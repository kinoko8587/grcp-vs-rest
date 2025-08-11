package app

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"time"
)

// BulkService handles bulk data processing operations
type BulkService struct{}

func NewBulkService() *BulkService {
	return &BulkService{}
}

// BulkRequest represents the input for bulk processing
type BulkRequest struct {
	Data      []byte `json:"data"`
	Count     int32  `json:"count"`
	Operation string `json:"operation"`
}

// BulkResponse represents the output of bulk processing
type BulkResponse struct {
	Processed      int32   `json:"processed"`
	Size           int64   `json:"size"`
	Checksum       string  `json:"checksum"`
	ProcessingTime float64 `json:"processing_time_ms"`
}

// ProcessBulk simulates bulk data processing operations
func (s *BulkService) ProcessBulk(ctx context.Context, req BulkRequest) (BulkResponse, error) {
	start := time.Now()

	if req.Data == nil || len(req.Data) == 0 {
		return BulkResponse{}, errors.New("data is required")
	}

	if req.Count <= 0 {
		req.Count = 1
	}

	// Validate operation type
	validOps := map[string]bool{
		"process":   true,
		"transform": true,
		"validate":  true,
		"compress":  true,
		"hash":      true,
	}
	
	if req.Operation == "" {
		req.Operation = "process"
	}
	
	if !validOps[req.Operation] {
		return BulkResponse{}, errors.New("invalid operation type")
	}

	// Simulate different types of processing
	processedData := s.simulateProcessing(req.Data, req.Operation, req.Count)
	
	// Calculate checksum
	hasher := md5.New()
	hasher.Write(processedData)
	checksum := hex.EncodeToString(hasher.Sum(nil))
	
	processingTime := time.Since(start)
	
	return BulkResponse{
		Processed:      req.Count,
		Size:           int64(len(processedData)),
		Checksum:       checksum,
		ProcessingTime: float64(processingTime.Nanoseconds()) / 1e6, // Convert to milliseconds
	}, nil
}

// simulateProcessing performs different operations on the data
func (s *BulkService) simulateProcessing(data []byte, operation string, count int32) []byte {
	result := make([]byte, len(data))
	copy(result, data)
	
	switch operation {
	case "transform":
		// Simple transformation: XOR with pattern
		pattern := byte(0x55)
		for i := range result {
			result[i] ^= pattern
		}
	case "validate":
		// Validation: check for specific patterns and mark invalid bytes
		for i := range result {
			if result[i] == 0x00 {
				result[i] = 0xFF // Mark null bytes as invalid
			}
		}
	case "compress":
		// Simple "compression": remove repeated bytes (simulation)
		compressed := make([]byte, 0, len(result))
		var prev byte = 0xFF
		for _, b := range result {
			if b != prev {
				compressed = append(compressed, b)
				prev = b
			}
		}
		result = compressed
	case "hash":
		// Hash chunks of the data
		chunkSize := len(data) / int(count)
		if chunkSize == 0 {
			chunkSize = 1
		}
		
		hashedResult := make([]byte, 0, len(data))
		for i := 0; i < len(data); i += chunkSize {
			end := i + chunkSize
			if end > len(data) {
				end = len(data)
			}
			
			chunk := data[i:end]
			hasher := md5.New()
			hasher.Write(chunk)
			hash := hasher.Sum(nil)
			hashedResult = append(hashedResult, hash...)
		}
		result = hashedResult
	case "process":
		fallthrough
	default:
		// Default processing: simulate some computational work
		// Perform simple operations that consume CPU cycles
		for iteration := int32(0); iteration < count; iteration++ {
			for i := range result {
				// Simple math operations to simulate processing
				result[i] = byte((int(result[i]) + int(iteration)) % 256)
			}
		}
	}
	
	return result
}

// GenerateTestData creates test data of specified size
func GenerateTestData(size int) []byte {
	data := make([]byte, size)
	
	// Fill with a pattern that's more realistic than random data
	// This creates a pattern that has some structure but isn't trivially compressible
	for i := 0; i < size; i++ {
		// Create a pattern based on position
		data[i] = byte((i*7 + i/100*13 + i/1000*19) % 256)
	}
	
	return data
}