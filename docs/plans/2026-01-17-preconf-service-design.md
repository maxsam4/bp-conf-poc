# Pre-Confirmation Service for Polygon

**Date:** 2026-01-17
**Status:** Approved

## Overview

A pre-confirmation service for Polygon that allows users to submit transactions and receive confirmation that they have been accepted into a block producer's mempool before block inclusion.

### Components

- **Pre-conf Gateway** - Single entry point for users. Accepts JSON-RPC requests, forwards to appropriate sidecar via gRPC, returns confirmation.
- **Pre-conf Sidecar** - Runs alongside each Bor block producer. Receives transactions from gateway, injects into Bor via IPC, confirms acceptance.
- **Bor (stateless mode)** - Standard Polygon Bor node for testing.

### Request Flow

```
User → [JSON-RPC] → Gateway → [gRPC] → Sidecar → [IPC] → Bor mempool
                        ↑                   |
                        └───── response ────┘
```

## Technical Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Language | Go | Bor ecosystem alignment, excellent networking performance |
| Internal Protocol | gRPC | Low latency, strongly typed, built-in streaming |
| External API | JSON-RPC over HTTP | Ethereum-compatible, familiar to users |
| Response Format | Minimal (hash + status) | Speed over richness for v1 |
| Bor Injection | eth_sendRawTransaction via IPC | No Bor modifications needed |
| Connection Management | Persistent pools | Zero connection overhead per request |
| Configuration | Static YAML files | Simple for v1 |
| BP Selection | Placeholder (first configured) | Ready for future enhancement |

## Project Structure

```
pre-confs/
├── cmd/
│   ├── gateway/          # Gateway binary
│   └── sidecar/          # Sidecar binary
├── proto/                # gRPC definitions
├── internal/
│   ├── gateway/          # Gateway logic
│   ├── sidecar/          # Sidecar logic
│   └── types/            # Shared types
├── docker/               # Docker configs
├── bench/                # Benchmark tooling
└── docs/plans/           # Design documents
```

## Gateway Design

### External API (JSON-RPC)

- Endpoint: `POST /`
- Method: `preconf_sendRawTransaction`
- Params: `[signedTxHex]`
- Response: `{txHash, status, timestamp}`

### Internal Components

```
┌─────────────────────────────────────────────────┐
│                    Gateway                       │
├─────────────────────────────────────────────────┤
│  HTTP Server (JSON-RPC)                         │
│       ↓                                         │
│  Request Handler                                │
│       ↓                                         │
│  Transaction Validator                          │
│       ↓                                         │
│  Block Producer Selector (placeholder)          │
│       ↓                                         │
│  Sidecar Connection Pool (persistent gRPC)      │
│       ↓                                         │
│  Response Builder                               │
└─────────────────────────────────────────────────┘
```

### Block Producer Selector (Placeholder)

```go
// Placeholder - returns first configured sidecar
func (s *Selector) GetActiveBP() *SidecarConn {
    return s.sidecars[0]
}
```

### Transaction Validation

Minimal validation at gateway level:

```go
func ValidateTx(rawTx []byte) error {
    // Min length - empty tx rejected
    if len(rawTx) < 10 {
        return ErrTxTooShort
    }

    // Max length - prevent memory abuse (128KB)
    if len(rawTx) > 131072 {
        return ErrTxTooLarge
    }

    // Valid hex check (if received as hex string)

    return nil
}
```

### Configuration (gateway.yaml)

```yaml
server:
  host: "0.0.0.0"
  port: 8545
  read_timeout: 10s
  write_timeout: 10s

sidecars:
  - name: "bp-1"
    address: "sidecar:9000"

validation:
  min_tx_size: 10
  max_tx_size: 131072  # 128KB

benchmark:
  enabled: false
```

### Error Handling

- Sidecar unreachable → return error immediately, no retry
- Invalid transaction → pass through Bor's error response
- Timeout → configurable, default 5 seconds

## Sidecar Design

### gRPC Service Definition

```protobuf
service PreconfSidecar {
  rpc SubmitTransaction(SubmitTxRequest) returns (SubmitTxResponse);
  rpc HealthCheck(Empty) returns (HealthResponse);
}

message SubmitTxRequest {
  bytes raw_tx = 1;
}

message SubmitTxResponse {
  string tx_hash = 1;
  Status status = 2;      // ACCEPTED, REJECTED, ERROR
  string error = 3;       // Populated if status != ACCEPTED
}

enum Status {
  ACCEPTED = 0;
  REJECTED = 1;
  ERROR = 2;
}
```

### Internal Flow

Sidecar is a pure passthrough - no validation:

```
┌─────────────────────────────────────────────────┐
│                   Sidecar                        │
├─────────────────────────────────────────────────┤
│  gRPC Server                                    │
│       ↓                                         │
│  Bor IPC Client (persistent connection)        │
│       ↓                                         │
│  eth_sendRawTransaction call                   │
│       ↓                                         │
│  Response mapper (Bor result → gRPC response)  │
└─────────────────────────────────────────────────┘
```

### Configuration (sidecar.yaml)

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

### IPC Connection

- Single persistent connection to `bor.ipc`
- Reconnect on failure with exponential backoff

## Security

### Trust Model

- Gateway is the trust boundary (external-facing)
- Sidecar trusts gateway (internal network only)
- Sidecar should NOT be exposed to public network

### Network Security

- Sidecar gRPC listens only on internal network / localhost
- No authentication needed between gateway↔sidecar (same trust zone)
- Gateway should have rate limiting for public endpoint (future enhancement)

## Benchmarking

### Enabling Benchmark Mode

Via flag or environment variable:
- `--benchmark` flag
- `BENCHMARK_MODE=true` env var

### Latency Breakdown Stages

```
User                Gateway              Sidecar              Bor
  │                    │                    │                   │
  ├─user_send─────────>│                    │                   │
  │                    ├─gateway_recv       │                   │
  │                    ├─gateway_send──────>│                   │
  │                    │                    ├─sidecar_recv      │
  │                    │                    ├─bor_submit───────>│
  │                    │                    │<──bor_response────┤
  │                    │                    ├─sidecar_send      │
  │                    │<───────────────────┤                   │
  │                    ├─gateway_response_recv                  │
  │                    ├─gateway_response_send                  │
  │<───────────────────┤                    │                   │
  ├─user_recv          │                    │                   │
```

### Stages

1. `user_send` - benchmark client sends request
2. `gateway_recv` - gateway receives request
3. `gateway_send` - gateway forwards to sidecar
4. `sidecar_recv` - sidecar receives from gateway
5. `bor_submit` - sidecar sends to Bor IPC
6. `bor_response` - sidecar gets Bor response
7. `sidecar_send` - sidecar sends response to gateway
8. `gateway_response_recv` - gateway receives from sidecar
9. `gateway_response_send` - gateway sends to user
10. `user_recv` - benchmark client receives response

### Log Format

Components log timestamps in structured format:
```json
{"stage":"gateway_recv","ts":1234567890123}
```

Benchmark tool correlates logs by request ID (added only in benchmark mode).

## Docker Setup

### Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    docker-compose.yml                    │
├─────────────────────────────────────────────────────────┤
│                                                         │
│   ┌──────────┐    ┌──────────┐    ┌──────────────────┐ │
│   │ Gateway  │───>│ Sidecar  │───>│ Bor (stateless)  │ │
│   │ :8545    │    │ :9000    │    │ IPC: /var/run/   │ │
│   └──────────┘    └──────────┘    │      bor/bor.ipc │ │
│        ▲                          └──────────────────┘ │
│        │                                    ▲           │
│   ┌──────────┐                              │           │
│   │ Bench    │ (only in benchmark mode)     │           │
│   │ Client   │                        shared volume     │
│   └──────────┘                         (IPC socket)     │
│                                                         │
└─────────────────────────────────────────────────────────┘
```

### Services

- `bor` - Polygon Bor in stateless/dev mode, exposes IPC via volume
- `sidecar` - Connects to Bor IPC, listens on :9000
- `gateway` - Connects to sidecar:9000, exposes :8545
- `bench` - Benchmark client (optional, via profile)

### Commands

```bash
# Start all services
docker compose up

# Run with benchmarks
docker compose --profile bench up
```

## Test Cases

### Unit Tests - Gateway

- `TestValidateTx_ValidHex` - accepts valid transaction bytes
- `TestValidateTx_TooShort` - rejects tx < 10 bytes
- `TestValidateTx_TooLarge` - rejects tx > 128KB
- `TestValidateTx_InvalidHex` - rejects malformed hex input
- `TestBPSelector_ReturnsFirstSidecar` - placeholder returns first configured
- `TestJSONRPC_ParseRequest` - parses valid preconf_sendRawTransaction
- `TestJSONRPC_InvalidMethod` - rejects unknown methods

### Unit Tests - Sidecar

- `TestSubmitTx_ForwardsToBor` - passes raw tx to IPC client
- `TestSubmitTx_MapsSuccess` - maps Bor success to ACCEPTED
- `TestSubmitTx_MapsError` - maps Bor error to REJECTED with message
- `TestHealthCheck_Healthy` - returns healthy when Bor IPC connected
- `TestHealthCheck_Unhealthy` - returns unhealthy when IPC disconnected

### Integration Tests (Docker)

- `TestEndToEnd_ValidTx` - submit valid tx, get ACCEPTED + tx hash
- `TestEndToEnd_InvalidTx` - submit invalid tx, get REJECTED + error
- `TestEndToEnd_SidecarDown` - sidecar unavailable, gateway returns error
- `TestEndToEnd_BorDown` - Bor unavailable, sidecar returns error
- `TestGatewayReconnect` - sidecar restarts, gateway reconnects

### Benchmark Tests

- `BenchmarkLatency_SingleTx` - measure full breakdown for one tx
- `BenchmarkLatency_Concurrent10` - 10 concurrent requests
- `BenchmarkLatency_Concurrent100` - 100 concurrent requests

## Error Responses

### JSON-RPC Error Format

```json
// Validation error
{"jsonrpc":"2.0","id":1,"error":{"code":-32602,"message":"tx too large"}}

// Sidecar unavailable
{"jsonrpc":"2.0","id":1,"error":{"code":-32000,"message":"sidecar unavailable"}}

// Bor rejection
{"jsonrpc":"2.0","id":1,"error":{"code":-32000,"message":"insufficient funds"}}
```

## Graceful Shutdown

- Gateway: drain in-flight requests, close sidecar connections
- Sidecar: drain in-flight requests, close Bor IPC

## Future Enhancements (Out of Scope for v1)

- Dynamic block producer selection
- Service discovery (Consul/etcd)
- Cryptographic commitments from block producers
- Rate limiting at gateway
- Metrics and observability (Prometheus)
- Authentication between gateway and sidecars
