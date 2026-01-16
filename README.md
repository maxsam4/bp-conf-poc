# BP-Conf: Block Producer Confirmation Service

A high-performance transaction confirmation service for Polygon that enables users to submit transactions and receive confirmation from block producers before block inclusion.

## Overview

BP-Conf provides a fast path for transaction submission by routing transactions directly to block producer sidecars running alongside Bor nodes. This enables sub-millisecond confirmation latencies for pre-confirmation use cases.

### Architecture

```
┌─────────────────────────────────────────────────────────────────────┐
│                           User/Client                                │
│                         (JSON-RPC HTTP)                              │
└─────────────────────────────────┬───────────────────────────────────┘
                                  │
                                  ▼
┌─────────────────────────────────────────────────────────────────────┐
│                            Gateway                                   │
│                          (Port 8545)                                 │
│  • Accepts eth_sendRawTransaction requests                          │
│  • Validates transaction format and size                            │
│  • Routes to appropriate block producer sidecar                     │
└─────────────────────────────────┬───────────────────────────────────┘
                                  │ gRPC
                                  ▼
┌─────────────────────────────────────────────────────────────────────┐
│                           Sidecar                                    │
│                          (Port 9000)                                 │
│  • Receives transactions from gateway                               │
│  • Submits to Bor via IPC                                           │
│  • Returns confirmation status                                       │
└─────────────────────────────────┬───────────────────────────────────┘
                                  │ IPC
                                  ▼
┌─────────────────────────────────────────────────────────────────────┐
│                          Bor Node                                    │
│                    (Polygon Execution Layer)                         │
└─────────────────────────────────────────────────────────────────────┘
```

### Components

| Component | Description | Port |
|-----------|-------------|------|
| **Gateway** | JSON-RPC HTTP server that accepts user transactions | 8545 |
| **Sidecar** | gRPC service running alongside Bor nodes | 9000 |
| **Bench** | Benchmarking client for performance testing | - |

## Requirements

- Go 1.24+
- Docker & Docker Compose
- Protocol Buffers compiler (`protoc`)
- Make

## Quick Start

### Using Docker Compose (Recommended)

Start all services including a local Bor node in dev mode:

```bash
# Start all services
make docker-up

# View logs
docker compose logs -f

# Stop services
make docker-down
```

### Local Development

1. **Generate Protocol Buffers:**
   ```bash
   make proto
   ```

2. **Build binaries:**
   ```bash
   make build
   ```

3. **Start Bor node** (dev mode):
   ```bash
   bor server --dev --dev.period=1 --syncmode=stateless \
       --ipcpath=/var/run/bor/bor.ipc
   ```

4. **Start Sidecar:**
   ```bash
   ./bin/sidecar -config configs/sidecar.yaml
   ```

5. **Start Gateway:**
   ```bash
   ./bin/gateway -config configs/gateway.yaml
   ```

## Usage

### Submitting Transactions

Send a raw transaction via JSON-RPC:

```bash
curl -X POST http://localhost:8545 \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc": "2.0",
    "method": "eth_sendRawTransaction",
    "params": ["0xf86c0a8502540be400825208944bbeeb066ed09b7aed07bf39eee0460dfa26152088016345785d8a00008025a0c8e1f25e9dd5da..."],
    "id": 1
  }'
```

**Response:**
```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": "0x88df016429689c079f3b2f6ad39fa052532c56795b733da78a91ebe6a713944b"
}
```

### Validation Rules

| Rule | Value |
|------|-------|
| Minimum transaction size | 10 bytes |
| Maximum transaction size | 128 KB |
| Required format | Hex-encoded with `0x` prefix |

## Project Structure

```
pre-confs/
├── cmd/
│   ├── gateway/          # Gateway HTTP server entrypoint
│   ├── sidecar/          # Sidecar gRPC server entrypoint
│   └── bench/            # Benchmark client entrypoint
├── internal/
│   ├── gateway/          # Gateway business logic
│   │   ├── server.go         # HTTP server and handlers
│   │   ├── jsonrpc.go        # JSON-RPC protocol handling
│   │   ├── sidecar_client.go # gRPC client pool
│   │   ├── bp_selector.go    # Block producer selection
│   │   └── validation.go     # Transaction validation
│   ├── sidecar/          # Sidecar business logic
│   │   ├── server.go         # gRPC server implementation
│   │   └── bor_client.go     # Bor IPC client
│   └── types/            # Shared types
│       ├── config.go         # Configuration structures
│       ├── errors.go         # Error definitions
│       └── benchmark.go      # Benchmark timing stages
├── proto/
│   └── bpconf/v1/        # Protocol buffer definitions
├── configs/              # Configuration files
├── docker/               # Dockerfiles
├── scripts/              # Utility scripts
├── tests/                # Integration tests
├── docs/                 # Documentation
└── benchmark_results/    # Benchmark output data
```

## Configuration

### Gateway Configuration (`configs/gateway.yaml`)

```yaml
server:
  host: "0.0.0.0"
  port: 8545
  read_timeout: 10s
  write_timeout: 10s

sidecars:
  - name: "bp-1"
    address: "localhost:9000"

validation:
  min_tx_size: 10
  max_tx_size: 131072  # 128 KB

benchmark:
  enabled: false
```

### Sidecar Configuration (`configs/sidecar.yaml`)

```yaml
server:
  host: "0.0.0.0"
  port: 9000

bor:
  ipc_path: "/var/run/bor/bor.ipc"
  timeout: 2s
  reconnect_interval: 1s

benchmark:
  enabled: false
```

## Running Tests

### Unit Tests

```bash
make test
```

### Integration Tests

Requires running services:

```bash
make docker-up
make test-integration
```

## Benchmarking

### Quick Benchmark

Run a quick benchmark with default settings (100 requests, 10 concurrent):

```bash
make bench
```

### Comprehensive Benchmark

Use the benchmark script for detailed performance analysis:

```bash
# Usage: ./scripts/benchmark.sh <requests> <concurrency>

# Run 10,000 requests with 5 concurrent connections
./scripts/benchmark.sh 10000 5

# Run 1,000 requests with 10 concurrent connections
./scripts/benchmark.sh 1000 10
```

### Benchmark Output

Results are saved to `benchmark_results/<timestamp>/`:
- `summary.txt` - Statistical summary
- `benchmark_data.csv` - Full timing data per request
- `*_logs.txt` - Raw logs from each service

### Benchmark Stages

The benchmark tracks 10 timing stages through the request lifecycle:

| Stage | Description |
|-------|-------------|
| `user_send` | Client sends request |
| `gateway_recv` | Gateway receives request |
| `gateway_send` | Gateway forwards to sidecar |
| `sidecar_recv` | Sidecar receives request |
| `bor_submit` | Sidecar submits to Bor |
| `bor_response` | Bor returns response |
| `sidecar_send` | Sidecar responds to gateway |
| `gateway_response_recv` | Gateway receives response |
| `gateway_response_send` | Gateway sends to client |
| `user_recv` | Client receives response |

## Benchmark Results

### Test Environment
- Bor: Dev mode with 1-second block period, stateless syncmode
- All services running in Docker containers on the same host

### Results Summary

| Configuration | Requests | Concurrency | Avg Latency | P50 | P95 | P99 | Max |
|---------------|----------|-------------|-------------|-----|-----|-----|-----|
| Low Load | 10,000 | 1 | 0.595 ms | 0.580 ms | 0.796 ms | 1.082 ms | 7.822 ms |
| Medium Load | 10,000 | 5 | 0.762 ms | 0.694 ms | 1.224 ms | 1.582 ms | 8.280 ms |
| High Load | 1,000 | 10 | 1.617 ms | 1.400 ms | 2.857 ms | 8.479 ms | 8.720 ms |

### Detailed Latency Breakdown (10,000 requests, 1 concurrent)

| Stage Transition | Avg (µs) | P50 (µs) | P95 (µs) | P99 (µs) |
|------------------|----------|----------|----------|----------|
| gateway_recv → gateway_send | 26.5 | 26.2 | 37.6 | 51.8 |
| gateway_send → sidecar_recv | 121.4 | 120.5 | 163.6 | 244.8 |
| sidecar_recv → bor_submit | 8.2 | 8.2 | 12.4 | 19.0 |
| bor_submit → bor_response | 150.4 | 147.0 | 205.7 | 281.9 |
| bor_response → sidecar_send | 8.3 | 8.1 | 12.3 | 19.0 |
| sidecar_send → gateway_response_recv | 87.2 | 86.0 | 116.0 | 163.2 |
| gateway_response_recv → gateway_response_send | 9.1 | 8.9 | 13.7 | 21.6 |

### Detailed Latency Breakdown (10,000 requests, 5 concurrent)

| Stage Transition | Avg (µs) | P50 (µs) | P95 (µs) | P99 (µs) |
|------------------|----------|----------|----------|----------|
| gateway_recv → gateway_send | 32.0 | 25.2 | 70.9 | 151.1 |
| gateway_send → sidecar_recv | 150.8 | 132.6 | 260.8 | 425.7 |
| sidecar_recv → bor_submit | 12.1 | 7.4 | 40.6 | 91.8 |
| bor_submit → bor_response | 175.9 | 162.0 | 293.5 | 447.6 |
| bor_response → sidecar_send | 10.6 | 7.4 | 31.0 | 68.2 |
| sidecar_send → gateway_response_recv | 114.7 | 100.0 | 217.2 | 366.9 |
| gateway_response_recv → gateway_response_send | 15.9 | 8.4 | 62.7 | 140.3 |

### Detailed Latency Breakdown (1,000 requests, 10 concurrent)

| Stage Transition | Avg (µs) | P50 (µs) | P95 (µs) | P99 (µs) |
|------------------|----------|----------|----------|----------|
| gateway_recv → gateway_send | 83.3 | 38.0 | 322.2 | 612.0 |
| gateway_send → sidecar_recv | 329.9 | 219.7 | 770.1 | 5657.7 |
| sidecar_recv → bor_submit | 32.4 | 9.1 | 150.9 | 280.2 |
| bor_submit → bor_response | 325.1 | 280.8 | 687.7 | 994.2 |
| bor_response → sidecar_send | 26.5 | 8.6 | 109.9 | 296.7 |
| sidecar_send → gateway_response_recv | 213.6 | 165.4 | 528.6 | 806.8 |
| gateway_response_recv → gateway_response_send | 51.1 | 10.6 | 233.8 | 519.2 |

### Key Observations

1. **Bor submission is the bottleneck**: The `bor_submit → bor_response` stage consistently accounts for ~25-30% of total latency
2. **Network hops add up**: gRPC round-trips (gateway↔sidecar) contribute significantly to latency
3. **Latency scales with concurrency**: Higher concurrency increases contention, especially at P99
4. **Sub-millisecond median latency**: Achievable at low-to-medium load levels

## Make Targets

| Target | Description |
|--------|-------------|
| `make proto` | Generate Protocol Buffer code |
| `make build` | Build all binaries |
| `make test` | Run unit tests |
| `make test-integration` | Run integration tests |
| `make clean` | Remove built binaries |
| `make docker-up` | Start all services with Docker Compose |
| `make docker-down` | Stop and remove containers |
| `make bench` | Run quick benchmark |

## gRPC API

### BpconfSidecar Service

```protobuf
service BpconfSidecar {
  rpc SubmitTransaction(SubmitTxRequest) returns (SubmitTxResponse);
  rpc HealthCheck(HealthCheckRequest) returns (HealthCheckResponse);
}

message SubmitTxRequest {
  bytes raw_tx = 1;
  string request_id = 2;  // Only in benchmark mode
}

message SubmitTxResponse {
  string tx_hash = 1;
  Status status = 2;      // ACCEPTED, REJECTED, ERROR
  string error = 3;
}
```