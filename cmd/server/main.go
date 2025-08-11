package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/chenpinjung/go-grpc-rest-bench/api/proto"
	"github.com/chenpinjung/go-grpc-rest-bench/internal/app"
	grpcService "github.com/chenpinjung/go-grpc-rest-bench/internal/grpc"
	"github.com/chenpinjung/go-grpc-rest-bench/internal/rest"
	"google.golang.org/grpc"
)

const (
	restPort = ":8080"
	grpcPort = ":50051"
)

func main() {
	// Initialize shared services
	pingService := app.NewPingService()
	echoService := app.NewEchoService()
	bulkService := app.NewBulkService()
	
	// Initialize repository and seed with data
	repo := app.NewInMemoryRepository()
	repo.SeedData()
	itemService := app.NewItemService(repo)

	// Start REST server
	restHandler := rest.NewHandler(pingService, echoService, itemService, bulkService)
	go func() {
		log.Printf("Starting REST server on %s", restPort)
		if err := http.ListenAndServe(restPort, restHandler.RegisterRoutes()); err != nil {
			log.Fatalf("Failed to start REST server: %v", err)
		}
	}()

	// Start gRPC server
	grpcServer := grpc.NewServer()
	grpcSvc := grpcService.NewService(pingService, echoService, itemService, bulkService)
	bench.RegisterBenchServiceServer(grpcServer, grpcSvc)

	lis, err := net.Listen("tcp", grpcPort)
	if err != nil {
		log.Fatalf("Failed to listen on %s: %v", grpcPort, err)
	}

	go func() {
		log.Printf("Starting gRPC server on %s", grpcPort)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("Failed to start gRPC server: %v", err)
		}
	}()

	// Wait for interrupt
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	<-sigCh

	fmt.Println("\nShutting down servers...")
	grpcServer.GracefulStop()
}