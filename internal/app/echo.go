package app

import (
	"context"
)

// EchoService handles echo operations (transport-agnostic)
type EchoService struct{}

func NewEchoService() *EchoService {
	return &EchoService{}
}

// EchoData represents the data for echo operations
type EchoData struct {
	Message string
	Number  int32
	Items   []string
}

// Echo processes an echo request - simply returns the same data
func (s *EchoService) Echo(ctx context.Context, data EchoData) (EchoData, error) {
	// Simple echo - return the same data
	// This tests serialization/deserialization overhead
	return data, nil
}