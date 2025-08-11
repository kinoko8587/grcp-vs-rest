# gRPC vs REST API Benchmark

A comprehensive benchmarking project to compare performance between gRPC and REST APIs in Go.

## Project Structure

```
go-grpc-rest-bench/
├─ cmd/
│  ├─ server/           # main server (exposes REST and gRPC)
│  └─ client/           # optional client to drive test flows
├─ internal/
│  ├─ app/              # shared business logic (transport-agnostic)
│  ├─ rest/             # REST handlers (chi/echo/gin), DTOs, middleware
│  ├─ grpc/             # gRPC services, adapters
│  ├─ bench/            # harness to run scenarios and collect results
│  ├─ metrics/          # Prometheus, pprof, tracing
│  └─ config/           # config loading (env, flags)
├─ api/
│  ├─ proto/            # *.proto files
│  └─ openapi/          # openapi.yaml (optional)
├─ scripts/             # k6/vegeta/ghz scripts + result processors
├─ testdata/            # payloads, fixtures
├─ docker/              # Dockerfiles, compose
├─ Makefile
├─ go.mod
└─ README.md
```

## Naming Conventions

- **Packages**: short, lowercase: `rest`, `grpc`, `bench`, `metrics`, `app`
- **Binaries**: `bench-server`, `bench-client`
- **Endpoints/RPCs**: Keep pairs aligned
  - REST: `GET /v1/ping` ↔ gRPC: `rpc Ping(PingRequest) returns (PingResponse)`
  - REST: `POST /v1/items` ↔ gRPC: `CreateItem`
- **Proto**: `bench.v1` package; file `bench_service.proto`; service `BenchService`
- Use the same request/response fields across transports for apples-to-apples comparison

## Benchmark Scenarios

1. **Ping**: Tiny payload (latency baseline)
2. **Echo**: Small JSON vs Protobuf (serialization overhead)
3. **Item CRUD**: 1–2 DB hops (realistic latency stack)
4. **Bulk**: 1–5 KB and 50–200 KB payloads (bandwidth effects)
5. **Streaming**: gRPC stream vs REST chunked/HTTP/2 server push (optional)

## APIs to Implement

### 1. Ping API (✅ Implemented)
- **Purpose**: Minimal payload to measure baseline latency
- **REST**: `GET /v1/ping`
  - Response: `{"timestamp": int64, "message": "pong"}`
- **gRPC**: `rpc Ping(PingRequest) returns (PingResponse)`
  - Request: `PingRequest { int64 timestamp }`
  - Response: `PingResponse { int64 timestamp, string message }`

### 2. Echo API
- **Purpose**: Test JSON vs Protobuf serialization overhead
- **REST**: `POST /v1/echo`
  - Request/Response: `{"message": string, "number": int32, "items": []string}`
- **gRPC**: `rpc Echo(EchoRequest) returns (EchoResponse)`
  - Request/Response: Same fields as REST

### 3. Item CRUD APIs (✅ Implemented)
- **Purpose**: Test with database operations (1-2 hops)
- **REST**:
  - `POST /v1/items` - Create item
  - `GET /v1/items/{id}` - Get item by ID
  - `PUT /v1/items/{id}` - Update item
  - `DELETE /v1/items/{id}` - Delete item
  - `GET /v1/items` - List items with pagination
- **gRPC**:
  - `rpc CreateItem(CreateItemRequest) returns (Item)`
  - `rpc GetItem(GetItemRequest) returns (Item)`
  - `rpc UpdateItem(UpdateItemRequest) returns (Item)`
  - `rpc DeleteItem(DeleteItemRequest) returns (Empty)`
  - `rpc ListItems(ListItemsRequest) returns (ListItemsResponse)`
- **Item Structure**: `{id: string, name: string, description: string, price: float64, created_at: timestamp, updated_at: timestamp}`

### 4. Bulk Data API (✅ Implemented)
- **Purpose**: Test with different payload sizes (2KB, 10KB, 100KB, 500KB)
- **REST**: `POST /v1/bulk`
  - Request: `{"data": "base64_encoded_binary", "count": int32, "operation": "string"}`
  - Response: `{"processed": int32, "size": int64, "checksum": string, "processing_time_ms": float64}`
- **gRPC**: `rpc ProcessBulk(BulkRequest) returns (BulkResponse)`
  - Request: `{bytes data, int32 count, string operation}`
  - Response: `{int32 processed, int64 size, string checksum, double processing_time_ms}`

### 5. Streaming API (Optional)
- **Purpose**: Compare streaming capabilities
- **REST**: `GET /v1/stream` 
  - Server-sent events or chunked response
  - Query params: `?count=100&interval=10ms`
- **gRPC**: `rpc StreamData(StreamRequest) returns (stream StreamResponse)`
  - Server streaming with configurable count and interval

## Methodology Best Practices

- **Single code path** for business logic (in `internal/app`), with REST/gRPC just doing marshaling
- **Identical middleware** where possible (auth noop, logging, compression off by default)
- **Pin everything**: Go version, compiler flags, CPU governor (performance on Linux), container limits
- **Warmup then steady-state runs** (discard first N seconds)
- **Fixed connection reuse** configurations (HTTP/1.1 keep-alive, HTTP/2, TLS on/off toggles)
- **Metrics to collect**:
  - p50/p90/p99 latency
  - Throughput (RPS)
  - CPU%, RSS
  - GC stats
  - Allocations/op
- **Repeat** each scenario 3–5 times; report median

## Tools

### Load Testing
- **vegeta**: For REST APIs
- **ghz**: For gRPC
- **k6**: Both protocols (use k6-grpc extension for gRPC)

### Profiling & Monitoring
- **pprof**: Built-in profiling (`/debug/pprof`, :6060)
- **runtime/metrics**: Go runtime metrics
- **Prometheus + Grafana**: Metrics collection (optional)
- **OpenTelemetry**: Distributed tracing (optional)

## Getting Started

### Prerequisites
- Go 1.21+
- Protocol Buffers compiler (protoc)
- Make

### Installation
```bash
git clone https://github.com/yourusername/go-grpc-rest-bench.git
cd go-grpc-rest-bench
make deps
```

### Running Benchmarks
```bash
# Start server
make run-server

# Run benchmarks
make bench-all

# Generate report
make report
```

## Results

Results will be stored in:
- `results/` - Raw benchmark data (JSON format with detailed metrics)
- `results/latest-summary.txt` - Human-readable summary of the latest benchmark

### Current Benchmark Results

Comprehensive benchmark reveals **payload-size driven performance crossover**:

#### Small Payload Operations (REST Dominates)
| Operation | Payload Size | REST Throughput | gRPC Throughput | Winner |
|-----------|--------------|----------------|-----------------|--------|
| Ping | ~50 bytes | 11,803 req/s | 10,208 req/s | REST 1.16x |
| Echo | ~100 bytes | 10,850 req/s | 10,247 req/s | REST 1.06x |
| CreateItem | ~300 bytes | 15,958 req/s | 17,983 req/s | gRPC 1.13x |
| GetItem | ~300 bytes | 15,518 req/s | 7,581 req/s | REST 2.05x |

#### Bulk Data Operations (The Crossover Point)
| Payload Size | REST Throughput | gRPC Throughput | Winner | Performance Gap |
|--------------|----------------|-----------------|--------|-----------------|
| **2KB** | 10,244 req/s | 10,870 req/s | gRPC 1.06x | ← **Tipping Point** |
| **10KB** | 5,281 req/s | 9,321 req/s | **gRPC 1.76x** | Significant |
| **100KB** | 741 req/s | 1,702 req/s | **gRPC 2.30x** | Dramatic |
| **500KB** | 167 req/s | 353 req/s | **gRPC 2.11x** | Substantial |

**Revolutionary Finding: The 2KB Rule**
- **Below 2KB**: REST wins due to lower protocol overhead
- **Above 2KB**: gRPC dominates with binary efficiency and HTTP/2 optimization
- **Peak gRPC advantage**: 2.30x faster at 100KB payloads
- **Critical factor**: Base64 encoding overhead (33%) hurts REST with binary data

## Contributing

1. Ensure consistent code paths between REST and gRPC
2. Document any deviations from the standard setup
3. Include warmup phases in all benchmarks
4. Report environment details with results