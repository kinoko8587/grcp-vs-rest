.PHONY: proto deps build run-server run-client bench-all clean

# Proto generation
proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		api/proto/bench_service.proto

# Install dependencies
deps:
	go mod download
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Build
build:
	go build -o bin/bench-server cmd/server/main.go
	go build -o bin/bench-client cmd/client/main.go

# Run server
run-server:
	go run cmd/server/main.go

# Run client
run-client:
	go run cmd/client/main.go

# Run benchmark
bench:
	go run cmd/bench/main.go

# Run benchmark with custom iterations
bench-heavy:
	go run cmd/bench/main.go -iterations=10000 -warmup=1000

# Clean
clean:
	rm -rf bin/
	rm -f api/proto/*.pb.go
	rm -rf results/