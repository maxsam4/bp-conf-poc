# CLAUDE.md - Project Context for AI Assistants

> **Keep this file updated** when adding new components, changing architecture, or modifying build/test commands. This saves context and avoids redundant codebase scanning.

## Project Summary

**BP-Conf**: Transaction pre-confirmation service for Polygon. Routes transactions from users through a gateway to sidecars running alongside Bor nodes.

**Stack**: Go 1.24, gRPC, Protocol Buffers, Docker Compose

## Architecture

```
User (HTTP:8545) → Gateway → Sidecar (gRPC:9000) → Bor (IPC)
```

- **Gateway**: JSON-RPC HTTP server, validates txs, routes to sidecars
- **Sidecar**: gRPC server, submits txs to Bor via IPC
- **Bench**: Load testing client with 10-stage latency tracking

## Key Paths

| What | Path |
|------|------|
| Gateway main | `cmd/gateway/main.go` |
| Sidecar main | `cmd/sidecar/main.go` |
| Bench main | `cmd/bench/main.go` |
| Gateway logic | `internal/gateway/` |
| Sidecar logic | `internal/sidecar/` |
| Shared types | `internal/types/` |
| Proto definition | `proto/bpconf/v1/sidecar.proto` |
| Gateway config | `configs/gateway.yaml`, `configs/gateway.docker.yaml` |
| Sidecar config | `configs/sidecar.yaml`, `configs/sidecar.docker.yaml` |
| Docker Compose | `docker-compose.yml` |
| Dockerfiles | `docker/Dockerfile.{gateway,sidecar,bench}` |
| Benchmark script | `scripts/benchmark.sh` |
| Integration tests | `tests/integration_test.go` |

## Commands

```bash
# Build
make proto          # Generate protobuf code
make build          # Build all binaries to bin/

# Test
make test           # Unit tests
make test-integration  # Integration tests (needs running services)

# Docker
make docker-up      # Start all services
make docker-down    # Stop and cleanup

# Benchmark
make bench                        # Quick benchmark (100 req, 10 concurrent)
./scripts/benchmark.sh 10000 5    # Custom: <requests> <concurrency>
```

## Configuration

**Gateway** (port 8545):
- `sidecars`: list of sidecar addresses
- `validation.min_tx_size`: 10 bytes
- `validation.max_tx_size`: 131072 (128KB)

**Sidecar** (port 9000):
- `bor.ipc_path`: IPC socket path
- `bor.timeout`: 2s

**Benchmark mode**: Set `BENCHMARK_MODE=true` env var to enable timing logs.

## Code Patterns

- **JSON-RPC**: Only `eth_sendRawTransaction` supported
- **Errors**: Defined in `internal/types/errors.go`
- **gRPC**: Generated from proto, client pool in `internal/gateway/sidecar_client.go`
- **Validation**: Hex decoding + size checks in `internal/gateway/validation.go`
- **BP Selection**: Placeholder in `internal/gateway/bp_selector.go` (returns first sidecar)

## Benchmark Stages

10 timing points tracked when `BENCHMARK_MODE=true`:
1. user_send → 2. gateway_recv → 3. gateway_send → 4. sidecar_recv → 5. bor_submit → 6. bor_response → 7. sidecar_send → 8. gateway_response_recv → 9. gateway_response_send → 10. user_recv

## Performance Baseline

| Load | Requests | Concurrency | Avg | P99 |
|------|----------|-------------|-----|-----|
| Low | 10k | 1 | 0.6ms | 1.1ms |
| Med | 10k | 5 | 0.8ms | 1.6ms |
| High | 1k | 10 | 1.6ms | 8.5ms |

---

**Last updated**: 2026-01-17
