package app

import (
	"context"
	"time"
)

// PingService handles ping operations (transport-agnostic)
type PingService struct{}

func NewPingService() *PingService {
	return &PingService{}
}

// Ping processes a ping request
func (s *PingService) Ping(ctx context.Context, timestamp int64) (int64, string, error) {
	// Simple business logic - return current timestamp and a message
	return time.Now().UnixNano(), "pong", nil
}