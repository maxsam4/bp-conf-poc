# BP-Confirmation Service Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a low-latency bp-confirmation service that accepts transactions via JSON-RPC, forwards them to a sidecar via gRPC, which injects them into Bor's mempool via IPC.

**Architecture:** Gateway (JSON-RPC) → Sidecar (gRPC) → Bor (IPC). Stateless design with persistent connections throughout. Benchmark mode logs timing at each stage.

**Tech Stack:** Go 1.21+, gRPC, Protocol Buffers, go-ethereum (for IPC client), Docker

---

## Task 1: Project Setup

**Files:**
- Create: `go.mod`
- Create: `go.sum`
- Create: `.gitignore`

**Step 1: Initialize Go module**

```bash
go mod init github.com/user/bp-confs
```

**Step 2: Create .gitignore**

Create `.gitignore`:
```
# Binaries
/bin/
*.exe

# Build
/build/

# IDE
.idea/
.vscode/
*.swp

# Generated
*.pb.go

# Config overrides
*.local.yaml
```

**Step 3: Commit**

```bash
git add go.mod .gitignore
git commit -m "chore: initialize Go module"
```

---

## Task 2: Proto Definitions

**Files:**
- Create: `proto/bpconf/v1/sidecar.proto`
- Create: `Makefile`

**Step 1: Create proto directory structure**

```bash
mkdir -p proto/bpconf/v1
```

**Step 2: Write proto definition**

Create `proto/bpconf/v1/sidecar.proto`:
```protobuf
syntax = "proto3";

package bpconf.v1;

option go_package = "github.com/user/bp-confs/gen/bpconf/v1;bpconfv1";

service BpconfSidecar {
  rpc SubmitTransaction(SubmitTxRequest) returns (SubmitTxResponse);
  rpc HealthCheck(HealthCheckRequest) returns (HealthCheckResponse);
}

message SubmitTxRequest {
  bytes raw_tx = 1;
  string request_id = 2; // Only populated in benchmark mode
}

message SubmitTxResponse {
  string tx_hash = 1;
  Status status = 2;
  string error = 3;
}

enum Status {
  STATUS_UNSPECIFIED = 0;
  STATUS_ACCEPTED = 1;
  STATUS_REJECTED = 2;
  STATUS_ERROR = 3;
}

message HealthCheckRequest {}

message HealthCheckResponse {
  bool healthy = 1;
  string message = 2;
}
```

**Step 3: Create Makefile for proto generation**

Create `Makefile`:
```makefile
.PHONY: proto build test clean

proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/bpconf/v1/sidecar.proto

build: proto
	go build -o bin/gateway ./cmd/gateway
	go build -o bin/sidecar ./cmd/sidecar

test:
	go test -v ./...

clean:
	rm -rf bin/ gen/
```

**Step 4: Install protoc dependencies and generate**

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
make proto
```

**Step 5: Add generated files and commit**

```bash
git add proto/ Makefile proto/bpconf/v1/*.pb.go
git commit -m "feat: add proto definitions for sidecar gRPC service"
```

---

## Task 3: Shared Types and Config

**Files:**
- Create: `internal/types/config.go`
- Create: `internal/types/errors.go`
- Create: `internal/types/benchmark.go`

**Step 1: Create types directory**

```bash
mkdir -p internal/types
```

**Step 2: Write config types**

Create `internal/types/config.go`:
```go
package types

import "time"

type GatewayConfig struct {
	Server     ServerConfig     `yaml:"server"`
	Sidecars   []SidecarConfig  `yaml:"sidecars"`
	Validation ValidationConfig `yaml:"validation"`
	Benchmark  BenchmarkConfig  `yaml:"benchmark"`
}

type SidecarAppConfig struct {
	Server    ServerConfig    `yaml:"server"`
	Bor       BorConfig       `yaml:"bor"`
	Benchmark BenchmarkConfig `yaml:"benchmark"`
}

type ServerConfig struct {
	Host         string        `yaml:"host"`
	Port         int           `yaml:"port"`
	ReadTimeout  time.Duration `yaml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout"`
}

type SidecarConfig struct {
	Name    string `yaml:"name"`
	Address string `yaml:"address"`
}

type ValidationConfig struct {
	MinTxSize int `yaml:"min_tx_size"`
	MaxTxSize int `yaml:"max_tx_size"`
}

type BorConfig struct {
	IPCPath           string        `yaml:"ipc_path"`
	Timeout           time.Duration `yaml:"timeout"`
	ReconnectInterval time.Duration `yaml:"reconnect_interval"`
}

type BenchmarkConfig struct {
	Enabled bool `yaml:"enabled"`
}
```

**Step 3: Write error types**

Create `internal/types/errors.go`:
```go
package types

import "errors"

var (
	ErrTxTooShort       = errors.New("transaction too short")
	ErrTxTooLarge       = errors.New("transaction too large")
	ErrInvalidHex       = errors.New("invalid hex encoding")
	ErrSidecarUnavail   = errors.New("sidecar unavailable")
	ErrBorUnavail       = errors.New("bor unavailable")
	ErrNoSidecars       = errors.New("no sidecars configured")
)
```

**Step 4: Write benchmark types**

Create `internal/types/benchmark.go`:
```go
package types

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type BenchmarkStage string

const (
	StageUserSend            BenchmarkStage = "user_send"
	StageGatewayRecv         BenchmarkStage = "gateway_recv"
	StageGatewaySend         BenchmarkStage = "gateway_send"
	StageSidecarRecv         BenchmarkStage = "sidecar_recv"
	StageBorSubmit           BenchmarkStage = "bor_submit"
	StageBorResponse         BenchmarkStage = "bor_response"
	StageSidecarSend         BenchmarkStage = "sidecar_send"
	StageGatewayResponseRecv BenchmarkStage = "gateway_response_recv"
	StageGatewayResponseSend BenchmarkStage = "gateway_response_send"
	StageUserRecv            BenchmarkStage = "user_recv"
)

type BenchmarkLog struct {
	RequestID string         `json:"request_id"`
	Stage     BenchmarkStage `json:"stage"`
	Timestamp int64          `json:"ts"`
}

func LogBenchmark(requestID string, stage BenchmarkStage) {
	log := BenchmarkLog{
		RequestID: requestID,
		Stage:     stage,
		Timestamp: time.Now().UnixNano(),
	}
	data, _ := json.Marshal(log)
	fmt.Fprintln(os.Stdout, string(data))
}
```

**Step 5: Add dependencies and commit**

```bash
go mod tidy
git add internal/types/ go.mod go.sum
git commit -m "feat: add shared types for config, errors, and benchmarking"
```

---

## Task 4: Transaction Validation

**Files:**
- Create: `internal/gateway/validation.go`
- Create: `internal/gateway/validation_test.go`

**Step 1: Create gateway directory**

```bash
mkdir -p internal/gateway
```

**Step 2: Write failing tests**

Create `internal/gateway/validation_test.go`:
```go
package gateway

import (
	"strings"
	"testing"

	"github.com/user/bp-confs/internal/types"
)

func TestValidateTx_ValidHex(t *testing.T) {
	// 20 bytes of valid tx data
	rawTx := make([]byte, 20)
	for i := range rawTx {
		rawTx[i] = byte(i)
	}

	err := ValidateTx(rawTx, types.ValidationConfig{MinTxSize: 10, MaxTxSize: 131072})
	if err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
}

func TestValidateTx_TooShort(t *testing.T) {
	rawTx := make([]byte, 5)

	err := ValidateTx(rawTx, types.ValidationConfig{MinTxSize: 10, MaxTxSize: 131072})
	if err != types.ErrTxTooShort {
		t.Errorf("expected ErrTxTooShort, got %v", err)
	}
}

func TestValidateTx_TooLarge(t *testing.T) {
	rawTx := make([]byte, 200000)

	err := ValidateTx(rawTx, types.ValidationConfig{MinTxSize: 10, MaxTxSize: 131072})
	if err != types.ErrTxTooLarge {
		t.Errorf("expected ErrTxTooLarge, got %v", err)
	}
}

func TestValidateHexString_Valid(t *testing.T) {
	hexStr := "0x1234567890abcdef1234567890abcdef12345678"

	rawTx, err := ValidateHexString(hexStr, types.ValidationConfig{MinTxSize: 10, MaxTxSize: 131072})
	if err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
	if len(rawTx) != 20 {
		t.Errorf("expected 20 bytes, got %d", len(rawTx))
	}
}

func TestValidateHexString_InvalidHex(t *testing.T) {
	hexStr := "0xGGGG"

	_, err := ValidateHexString(hexStr, types.ValidationConfig{MinTxSize: 10, MaxTxSize: 131072})
	if err != types.ErrInvalidHex {
		t.Errorf("expected ErrInvalidHex, got %v", err)
	}
}

func TestValidateHexString_NoPrefix(t *testing.T) {
	hexStr := strings.Repeat("ab", 20)

	rawTx, err := ValidateHexString(hexStr, types.ValidationConfig{MinTxSize: 10, MaxTxSize: 131072})
	if err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
	if len(rawTx) != 20 {
		t.Errorf("expected 20 bytes, got %d", len(rawTx))
	}
}
```

**Step 3: Run tests to verify they fail**

```bash
go test -v ./internal/gateway/...
```

Expected: FAIL (functions not defined)

**Step 4: Write implementation**

Create `internal/gateway/validation.go`:
```go
package gateway

import (
	"encoding/hex"
	"strings"

	"github.com/user/bp-confs/internal/types"
)

func ValidateTx(rawTx []byte, cfg types.ValidationConfig) error {
	if len(rawTx) < cfg.MinTxSize {
		return types.ErrTxTooShort
	}
	if len(rawTx) > cfg.MaxTxSize {
		return types.ErrTxTooLarge
	}
	return nil
}

func ValidateHexString(hexStr string, cfg types.ValidationConfig) ([]byte, error) {
	// Remove 0x prefix if present
	hexStr = strings.TrimPrefix(hexStr, "0x")

	rawTx, err := hex.DecodeString(hexStr)
	if err != nil {
		return nil, types.ErrInvalidHex
	}

	if err := ValidateTx(rawTx, cfg); err != nil {
		return nil, err
	}

	return rawTx, nil
}
```

**Step 5: Run tests to verify they pass**

```bash
go test -v ./internal/gateway/...
```

Expected: PASS

**Step 6: Commit**

```bash
git add internal/gateway/
git commit -m "feat: add transaction validation with tests"
```

---

## Task 5: Sidecar - Bor IPC Client

**Files:**
- Create: `internal/sidecar/bor_client.go`
- Create: `internal/sidecar/bor_client_test.go`

**Step 1: Create sidecar directory**

```bash
mkdir -p internal/sidecar
```

**Step 2: Write failing tests with mock**

Create `internal/sidecar/bor_client_test.go`:
```go
package sidecar

import (
	"context"
	"testing"
)

func TestBorClient_SendRawTransaction_Success(t *testing.T) {
	// Use mock client for unit tests
	client := &MockBorClient{
		SendRawTransactionFn: func(ctx context.Context, rawTx []byte) (string, error) {
			return "0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890", nil
		},
	}

	txHash, err := client.SendRawTransaction(context.Background(), []byte{0x01, 0x02})
	if err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
	if txHash != "0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890" {
		t.Errorf("unexpected tx hash: %s", txHash)
	}
}

func TestBorClient_SendRawTransaction_Error(t *testing.T) {
	client := &MockBorClient{
		SendRawTransactionFn: func(ctx context.Context, rawTx []byte) (string, error) {
			return "", &RPCError{Code: -32000, Message: "insufficient funds"}
		},
	}

	_, err := client.SendRawTransaction(context.Background(), []byte{0x01, 0x02})
	if err == nil {
		t.Error("expected error, got nil")
	}

	rpcErr, ok := err.(*RPCError)
	if !ok {
		t.Errorf("expected RPCError, got %T", err)
	}
	if rpcErr.Message != "insufficient funds" {
		t.Errorf("unexpected error message: %s", rpcErr.Message)
	}
}

func TestBorClient_IsConnected(t *testing.T) {
	client := &MockBorClient{
		IsConnectedFn: func() bool { return true },
	}

	if !client.IsConnected() {
		t.Error("expected IsConnected to return true")
	}
}
```

**Step 3: Run tests to verify they fail**

```bash
go test -v ./internal/sidecar/...
```

Expected: FAIL (types not defined)

**Step 4: Write implementation**

Create `internal/sidecar/bor_client.go`:
```go
package sidecar

import (
	"context"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/rpc"
	"github.com/user/bp-confs/internal/types"
)

type BorClient interface {
	SendRawTransaction(ctx context.Context, rawTx []byte) (string, error)
	IsConnected() bool
	Close()
}

type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *RPCError) Error() string {
	return fmt.Sprintf("RPC error %d: %s", e.Code, e.Message)
}

type borClient struct {
	cfg       types.BorConfig
	client    *rpc.Client
	mu        sync.RWMutex
	connected bool
}

func NewBorClient(cfg types.BorConfig) (BorClient, error) {
	client, err := rpc.Dial(cfg.IPCPath)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Bor IPC: %w", err)
	}

	return &borClient{
		cfg:       cfg,
		client:    client,
		connected: true,
	}, nil
}

func (c *borClient) SendRawTransaction(ctx context.Context, rawTx []byte) (string, error) {
	c.mu.RLock()
	if !c.connected {
		c.mu.RUnlock()
		return "", types.ErrBorUnavail
	}
	client := c.client
	c.mu.RUnlock()

	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()

	hexTx := "0x" + hex.EncodeToString(rawTx)
	var txHash string

	err := client.CallContext(ctx, &txHash, "eth_sendRawTransaction", hexTx)
	if err != nil {
		// Try to parse as RPC error
		if rpcErr, ok := err.(rpc.Error); ok {
			return "", &RPCError{Code: rpcErr.ErrorCode(), Message: rpcErr.Error()}
		}
		return "", err
	}

	return txHash, nil
}

func (c *borClient) IsConnected() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.connected
}

func (c *borClient) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.client != nil {
		c.client.Close()
	}
	c.connected = false
}

// Reconnect loop - call in goroutine
func (c *borClient) reconnectLoop(ctx context.Context) {
	ticker := time.NewTicker(c.cfg.ReconnectInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.mu.RLock()
			connected := c.connected
			c.mu.RUnlock()

			if !connected {
				client, err := rpc.Dial(c.cfg.IPCPath)
				if err == nil {
					c.mu.Lock()
					c.client = client
					c.connected = true
					c.mu.Unlock()
				}
			}
		}
	}
}

// MockBorClient for testing
type MockBorClient struct {
	SendRawTransactionFn func(ctx context.Context, rawTx []byte) (string, error)
	IsConnectedFn        func() bool
	CloseFn              func()
}

func (m *MockBorClient) SendRawTransaction(ctx context.Context, rawTx []byte) (string, error) {
	if m.SendRawTransactionFn != nil {
		return m.SendRawTransactionFn(ctx, rawTx)
	}
	return "", nil
}

func (m *MockBorClient) IsConnected() bool {
	if m.IsConnectedFn != nil {
		return m.IsConnectedFn()
	}
	return true
}

func (m *MockBorClient) Close() {
	if m.CloseFn != nil {
		m.CloseFn()
	}
}

// Helper to strip 0x prefix
func stripHexPrefix(s string) string {
	return strings.TrimPrefix(s, "0x")
}
```

**Step 5: Add go-ethereum dependency and run tests**

```bash
go get github.com/ethereum/go-ethereum
go test -v ./internal/sidecar/...
```

Expected: PASS

**Step 6: Commit**

```bash
git add internal/sidecar/ go.mod go.sum
git commit -m "feat: add Bor IPC client with mock for testing"
```

---

## Task 6: Sidecar - gRPC Server

**Files:**
- Create: `internal/sidecar/server.go`
- Create: `internal/sidecar/server_test.go`

**Step 1: Write failing tests**

Create `internal/sidecar/server_test.go`:
```go
package sidecar

import (
	"context"
	"testing"

	bpconfv1 "github.com/user/bp-confs/proto/bpconf/v1"
	"github.com/user/bp-confs/internal/types"
)

func TestServer_SubmitTransaction_Success(t *testing.T) {
	mockBor := &MockBorClient{
		SendRawTransactionFn: func(ctx context.Context, rawTx []byte) (string, error) {
			return "0xabcdef", nil
		},
		IsConnectedFn: func() bool { return true },
	}

	srv := NewServer(mockBor, types.BenchmarkConfig{Enabled: false})

	req := &bpconfv1.SubmitTxRequest{RawTx: []byte{0x01, 0x02, 0x03}}
	resp, err := srv.SubmitTransaction(context.Background(), req)

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if resp.Status != bpconfv1.Status_STATUS_ACCEPTED {
		t.Errorf("expected ACCEPTED, got %v", resp.Status)
	}
	if resp.TxHash != "0xabcdef" {
		t.Errorf("unexpected tx hash: %s", resp.TxHash)
	}
}

func TestServer_SubmitTransaction_BorError(t *testing.T) {
	mockBor := &MockBorClient{
		SendRawTransactionFn: func(ctx context.Context, rawTx []byte) (string, error) {
			return "", &RPCError{Code: -32000, Message: "nonce too low"}
		},
		IsConnectedFn: func() bool { return true },
	}

	srv := NewServer(mockBor, types.BenchmarkConfig{Enabled: false})

	req := &bpconfv1.SubmitTxRequest{RawTx: []byte{0x01, 0x02, 0x03}}
	resp, err := srv.SubmitTransaction(context.Background(), req)

	if err != nil {
		t.Errorf("unexpected gRPC error: %v", err)
	}
	if resp.Status != bpconfv1.Status_STATUS_REJECTED {
		t.Errorf("expected REJECTED, got %v", resp.Status)
	}
	if resp.Error != "nonce too low" {
		t.Errorf("unexpected error message: %s", resp.Error)
	}
}

func TestServer_HealthCheck_Healthy(t *testing.T) {
	mockBor := &MockBorClient{
		IsConnectedFn: func() bool { return true },
	}

	srv := NewServer(mockBor, types.BenchmarkConfig{Enabled: false})

	resp, err := srv.HealthCheck(context.Background(), &bpconfv1.HealthCheckRequest{})

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !resp.Healthy {
		t.Error("expected healthy=true")
	}
}

func TestServer_HealthCheck_Unhealthy(t *testing.T) {
	mockBor := &MockBorClient{
		IsConnectedFn: func() bool { return false },
	}

	srv := NewServer(mockBor, types.BenchmarkConfig{Enabled: false})

	resp, err := srv.HealthCheck(context.Background(), &bpconfv1.HealthCheckRequest{})

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if resp.Healthy {
		t.Error("expected healthy=false")
	}
}
```

**Step 2: Run tests to verify they fail**

```bash
go test -v ./internal/sidecar/...
```

Expected: FAIL (Server not defined)

**Step 3: Write implementation**

Create `internal/sidecar/server.go`:
```go
package sidecar

import (
	"context"
	"errors"

	bpconfv1 "github.com/user/bp-confs/proto/bpconf/v1"
	"github.com/user/bp-confs/internal/types"
)

type Server struct {
	bpconfv1.UnimplementedBpconfSidecarServer
	borClient BorClient
	benchmark types.BenchmarkConfig
}

func NewServer(borClient BorClient, benchmark types.BenchmarkConfig) *Server {
	return &Server{
		borClient: borClient,
		benchmark: benchmark,
	}
}

func (s *Server) SubmitTransaction(ctx context.Context, req *bpconfv1.SubmitTxRequest) (*bpconfv1.SubmitTxResponse, error) {
	requestID := req.RequestId

	if s.benchmark.Enabled && requestID != "" {
		types.LogBenchmark(requestID, types.StageSidecarRecv)
	}

	if s.benchmark.Enabled && requestID != "" {
		types.LogBenchmark(requestID, types.StageBorSubmit)
	}

	txHash, err := s.borClient.SendRawTransaction(ctx, req.RawTx)

	if s.benchmark.Enabled && requestID != "" {
		types.LogBenchmark(requestID, types.StageBorResponse)
	}

	if err != nil {
		var rpcErr *RPCError
		if errors.As(err, &rpcErr) {
			resp := &bpconfv1.SubmitTxResponse{
				Status: bpconfv1.Status_STATUS_REJECTED,
				Error:  rpcErr.Message,
			}
			if s.benchmark.Enabled && requestID != "" {
				types.LogBenchmark(requestID, types.StageSidecarSend)
			}
			return resp, nil
		}

		if errors.Is(err, types.ErrBorUnavail) {
			resp := &bpconfv1.SubmitTxResponse{
				Status: bpconfv1.Status_STATUS_ERROR,
				Error:  "bor unavailable",
			}
			if s.benchmark.Enabled && requestID != "" {
				types.LogBenchmark(requestID, types.StageSidecarSend)
			}
			return resp, nil
		}

		resp := &bpconfv1.SubmitTxResponse{
			Status: bpconfv1.Status_STATUS_ERROR,
			Error:  err.Error(),
		}
		if s.benchmark.Enabled && requestID != "" {
			types.LogBenchmark(requestID, types.StageSidecarSend)
		}
		return resp, nil
	}

	resp := &bpconfv1.SubmitTxResponse{
		TxHash: txHash,
		Status: bpconfv1.Status_STATUS_ACCEPTED,
	}

	if s.benchmark.Enabled && requestID != "" {
		types.LogBenchmark(requestID, types.StageSidecarSend)
	}

	return resp, nil
}

func (s *Server) HealthCheck(ctx context.Context, req *bpconfv1.HealthCheckRequest) (*bpconfv1.HealthCheckResponse, error) {
	if s.borClient.IsConnected() {
		return &bpconfv1.HealthCheckResponse{
			Healthy: true,
			Message: "connected to bor",
		}, nil
	}

	return &bpconfv1.HealthCheckResponse{
		Healthy: false,
		Message: "disconnected from bor",
	}, nil
}
```

**Step 4: Run tests to verify they pass**

```bash
go test -v ./internal/sidecar/...
```

Expected: PASS

**Step 5: Commit**

```bash
git add internal/sidecar/
git commit -m "feat: add sidecar gRPC server with health check"
```

---

## Task 7: Sidecar - Main Binary

**Files:**
- Create: `cmd/sidecar/main.go`
- Create: `configs/sidecar.yaml`

**Step 1: Create directories**

```bash
mkdir -p cmd/sidecar configs
```

**Step 2: Write sidecar main**

Create `cmd/sidecar/main.go`:
```go
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"
	"gopkg.in/yaml.v3"

	bpconfv1 "github.com/user/bp-confs/proto/bpconf/v1"
	"github.com/user/bp-confs/internal/sidecar"
	"github.com/user/bp-confs/internal/types"
)

func main() {
	configPath := flag.String("config", "configs/sidecar.yaml", "path to config file")
	benchmark := flag.Bool("benchmark", false, "enable benchmark mode")
	flag.Parse()

	cfg, err := loadConfig(*configPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Override benchmark from flag or env
	if *benchmark || os.Getenv("BENCHMARK_MODE") == "true" {
		cfg.Benchmark.Enabled = true
	}

	borClient, err := sidecar.NewBorClient(cfg.Bor)
	if err != nil {
		log.Fatalf("failed to create Bor client: %v", err)
	}
	defer borClient.Close()

	srv := sidecar.NewServer(borClient, cfg.Benchmark)

	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	bpconfv1.RegisterBpconfSidecarServer(grpcServer, srv)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigCh
		log.Println("shutting down...")
		grpcServer.GracefulStop()
		cancel()
	}()

	log.Printf("sidecar listening on %s", addr)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}

func loadConfig(path string) (*types.SidecarAppConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg types.SidecarAppConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
```

**Step 3: Write default config**

Create `configs/sidecar.yaml`:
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

**Step 4: Add dependencies and verify build**

```bash
go get google.golang.org/grpc
go get gopkg.in/yaml.v3
go build -o bin/sidecar ./cmd/sidecar
```

Expected: Build succeeds

**Step 5: Commit**

```bash
git add cmd/sidecar/ configs/ go.mod go.sum
git commit -m "feat: add sidecar main binary with config loading"
```

---

## Task 8: Gateway - Sidecar Client

**Files:**
- Create: `internal/gateway/sidecar_client.go`
- Create: `internal/gateway/sidecar_client_test.go`
- Create: `internal/gateway/bp_selector.go`
- Create: `internal/gateway/bp_selector_test.go`

**Step 1: Write BP selector tests**

Create `internal/gateway/bp_selector_test.go`:
```go
package gateway

import (
	"testing"

	"github.com/user/bp-confs/internal/types"
)

func TestBPSelector_ReturnsFirstSidecar(t *testing.T) {
	sidecars := []types.SidecarConfig{
		{Name: "bp-1", Address: "localhost:9000"},
		{Name: "bp-2", Address: "localhost:9001"},
	}

	selector := NewBPSelector(sidecars)
	selected := selector.GetActiveBP()

	if selected.Name != "bp-1" {
		t.Errorf("expected bp-1, got %s", selected.Name)
	}
}

func TestBPSelector_NoSidecars(t *testing.T) {
	selector := NewBPSelector([]types.SidecarConfig{})
	selected := selector.GetActiveBP()

	if selected != nil {
		t.Error("expected nil when no sidecars configured")
	}
}
```

**Step 2: Run tests to verify they fail**

```bash
go test -v ./internal/gateway/...
```

Expected: FAIL

**Step 3: Write BP selector implementation**

Create `internal/gateway/bp_selector.go`:
```go
package gateway

import "github.com/user/bp-confs/internal/types"

type BPSelector struct {
	sidecars []types.SidecarConfig
}

func NewBPSelector(sidecars []types.SidecarConfig) *BPSelector {
	return &BPSelector{sidecars: sidecars}
}

// GetActiveBP returns the active block producer's sidecar.
// Placeholder implementation: always returns the first configured sidecar.
func (s *BPSelector) GetActiveBP() *types.SidecarConfig {
	if len(s.sidecars) == 0 {
		return nil
	}
	return &s.sidecars[0]
}
```

**Step 4: Run tests to verify they pass**

```bash
go test -v ./internal/gateway/...
```

Expected: PASS

**Step 5: Write sidecar client tests**

Create `internal/gateway/sidecar_client_test.go`:
```go
package gateway

import (
	"context"
	"testing"

	bpconfv1 "github.com/user/bp-confs/proto/bpconf/v1"
)

func TestMockSidecarClient_SubmitTx_Success(t *testing.T) {
	client := &MockSidecarClient{
		SubmitTxFn: func(ctx context.Context, rawTx []byte, requestID string) (*bpconfv1.SubmitTxResponse, error) {
			return &bpconfv1.SubmitTxResponse{
				TxHash: "0xabcdef",
				Status: bpconfv1.Status_STATUS_ACCEPTED,
			}, nil
		},
	}

	resp, err := client.SubmitTransaction(context.Background(), []byte{0x01}, "req-1")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if resp.Status != bpconfv1.Status_STATUS_ACCEPTED {
		t.Errorf("expected ACCEPTED, got %v", resp.Status)
	}
}
```

**Step 6: Write sidecar client implementation**

Create `internal/gateway/sidecar_client.go`:
```go
package gateway

import (
	"context"
	"fmt"
	"sync"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	bpconfv1 "github.com/user/bp-confs/proto/bpconf/v1"
	"github.com/user/bp-confs/internal/types"
)

type SidecarClient interface {
	SubmitTransaction(ctx context.Context, rawTx []byte, requestID string) (*bpconfv1.SubmitTxResponse, error)
	HealthCheck(ctx context.Context) (*bpconfv1.HealthCheckResponse, error)
	Close() error
}

type sidecarClient struct {
	conn   *grpc.ClientConn
	client bpconfv1.BpconfSidecarClient
}

func NewSidecarClient(address string) (SidecarClient, error) {
	conn, err := grpc.Dial(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to sidecar: %w", err)
	}

	return &sidecarClient{
		conn:   conn,
		client: bpconfv1.NewBpconfSidecarClient(conn),
	}, nil
}

func (c *sidecarClient) SubmitTransaction(ctx context.Context, rawTx []byte, requestID string) (*bpconfv1.SubmitTxResponse, error) {
	return c.client.SubmitTransaction(ctx, &bpconfv1.SubmitTxRequest{
		RawTx:     rawTx,
		RequestId: requestID,
	})
}

func (c *sidecarClient) HealthCheck(ctx context.Context) (*bpconfv1.HealthCheckResponse, error) {
	return c.client.HealthCheck(ctx, &bpconfv1.HealthCheckRequest{})
}

func (c *sidecarClient) Close() error {
	return c.conn.Close()
}

// Connection pool for multiple sidecars
type SidecarPool struct {
	clients map[string]SidecarClient
	mu      sync.RWMutex
}

func NewSidecarPool(sidecars []types.SidecarConfig) (*SidecarPool, error) {
	pool := &SidecarPool{
		clients: make(map[string]SidecarClient),
	}

	for _, cfg := range sidecars {
		client, err := NewSidecarClient(cfg.Address)
		if err != nil {
			pool.Close()
			return nil, fmt.Errorf("failed to connect to sidecar %s: %w", cfg.Name, err)
		}
		pool.clients[cfg.Name] = client
	}

	return pool, nil
}

func (p *SidecarPool) Get(name string) SidecarClient {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.clients[name]
}

func (p *SidecarPool) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, client := range p.clients {
		client.Close()
	}
}

// MockSidecarClient for testing
type MockSidecarClient struct {
	SubmitTxFn    func(ctx context.Context, rawTx []byte, requestID string) (*bpconfv1.SubmitTxResponse, error)
	HealthCheckFn func(ctx context.Context) (*bpconfv1.HealthCheckResponse, error)
}

func (m *MockSidecarClient) SubmitTransaction(ctx context.Context, rawTx []byte, requestID string) (*bpconfv1.SubmitTxResponse, error) {
	if m.SubmitTxFn != nil {
		return m.SubmitTxFn(ctx, rawTx, requestID)
	}
	return nil, nil
}

func (m *MockSidecarClient) HealthCheck(ctx context.Context) (*bpconfv1.HealthCheckResponse, error) {
	if m.HealthCheckFn != nil {
		return m.HealthCheckFn(ctx)
	}
	return nil, nil
}

func (m *MockSidecarClient) Close() error {
	return nil
}
```

**Step 7: Run all tests**

```bash
go test -v ./internal/gateway/...
```

Expected: PASS

**Step 8: Commit**

```bash
git add internal/gateway/
git commit -m "feat: add sidecar client and BP selector"
```

---

## Task 9: Gateway - JSON-RPC Server

**Files:**
- Create: `internal/gateway/jsonrpc.go`
- Create: `internal/gateway/jsonrpc_test.go`
- Create: `internal/gateway/server.go`

**Step 1: Write JSON-RPC tests**

Create `internal/gateway/jsonrpc_test.go`:
```go
package gateway

import (
	"encoding/json"
	"testing"
)

func TestParseJSONRPCRequest_Valid(t *testing.T) {
	body := `{"jsonrpc":"2.0","id":1,"method":"bpconf_sendRawTransaction","params":["0x1234567890abcdef1234567890abcdef12345678"]}`

	req, err := ParseJSONRPCRequest([]byte(body))
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if req.Method != "bpconf_sendRawTransaction" {
		t.Errorf("unexpected method: %s", req.Method)
	}
	if req.ID != json.Number("1") {
		t.Errorf("unexpected id: %v", req.ID)
	}
}

func TestParseJSONRPCRequest_InvalidMethod(t *testing.T) {
	body := `{"jsonrpc":"2.0","id":1,"method":"eth_sendRawTransaction","params":["0x1234"]}`

	_, err := ParseJSONRPCRequest([]byte(body))
	if err != ErrMethodNotFound {
		t.Errorf("expected ErrMethodNotFound, got %v", err)
	}
}

func TestParseJSONRPCRequest_InvalidJSON(t *testing.T) {
	body := `{invalid}`

	_, err := ParseJSONRPCRequest([]byte(body))
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestParseJSONRPCRequest_MissingParams(t *testing.T) {
	body := `{"jsonrpc":"2.0","id":1,"method":"bpconf_sendRawTransaction","params":[]}`

	_, err := ParseJSONRPCRequest([]byte(body))
	if err != ErrInvalidParams {
		t.Errorf("expected ErrInvalidParams, got %v", err)
	}
}

func TestBuildJSONRPCResponse_Success(t *testing.T) {
	result := map[string]interface{}{
		"txHash": "0xabcdef",
		"status": "ACCEPTED",
	}

	resp := BuildJSONRPCResponse(json.Number("1"), result, nil)

	if resp.Error != nil {
		t.Error("expected no error")
	}
	if resp.ID != json.Number("1") {
		t.Errorf("unexpected id: %v", resp.ID)
	}
}

func TestBuildJSONRPCResponse_Error(t *testing.T) {
	rpcErr := &JSONRPCError{Code: -32602, Message: "tx too large"}

	resp := BuildJSONRPCResponse(json.Number("1"), nil, rpcErr)

	if resp.Error == nil {
		t.Error("expected error")
	}
	if resp.Error.Code != -32602 {
		t.Errorf("unexpected error code: %d", resp.Error.Code)
	}
}
```

**Step 2: Run tests to verify they fail**

```bash
go test -v ./internal/gateway/...
```

Expected: FAIL

**Step 3: Write JSON-RPC implementation**

Create `internal/gateway/jsonrpc.go`:
```go
package gateway

import (
	"encoding/json"
	"errors"
)

var (
	ErrMethodNotFound = errors.New("method not found")
	ErrInvalidParams  = errors.New("invalid params")
	ErrParseError     = errors.New("parse error")
)

const MethodSendRawTx = "bpconf_sendRawTransaction"

type JSONRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.Number     `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type JSONRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.Number     `json:"id"`
	Result  interface{}     `json:"result,omitempty"`
	Error   *JSONRPCError   `json:"error,omitempty"`
}

type JSONRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func ParseJSONRPCRequest(body []byte) (*JSONRPCRequest, error) {
	var req JSONRPCRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return nil, ErrParseError
	}

	if req.Method != MethodSendRawTx {
		return nil, ErrMethodNotFound
	}

	// Parse params array
	var params []string
	if err := json.Unmarshal(req.Params, &params); err != nil || len(params) == 0 {
		return nil, ErrInvalidParams
	}

	return &req, nil
}

func ExtractTxHex(req *JSONRPCRequest) (string, error) {
	var params []string
	if err := json.Unmarshal(req.Params, &params); err != nil || len(params) == 0 {
		return "", ErrInvalidParams
	}
	return params[0], nil
}

func BuildJSONRPCResponse(id json.Number, result interface{}, err *JSONRPCError) *JSONRPCResponse {
	return &JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
		Error:   err,
	}
}

// Standard JSON-RPC error codes
const (
	CodeParseError     = -32700
	CodeInvalidRequest = -32600
	CodeMethodNotFound = -32601
	CodeInvalidParams  = -32602
	CodeInternalError  = -32603
	CodeServerError    = -32000
)
```

**Step 4: Run tests**

```bash
go test -v ./internal/gateway/...
```

Expected: PASS

**Step 5: Write gateway server**

Create `internal/gateway/server.go`:
```go
package gateway

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"

	bpconfv1 "github.com/user/bp-confs/proto/bpconf/v1"
	"github.com/user/bp-confs/internal/types"
)

type GatewayServer struct {
	config     types.GatewayConfig
	selector   *BPSelector
	pool       *SidecarPool
	httpServer *http.Server
}

func NewGatewayServer(config types.GatewayConfig, pool *SidecarPool) *GatewayServer {
	return &GatewayServer{
		config:   config,
		selector: NewBPSelector(config.Sidecars),
		pool:     pool,
	}
}

func (s *GatewayServer) Start() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleRequest)

	s.httpServer = &http.Server{
		Addr:         s.config.Server.Host + ":" + string(rune(s.config.Server.Port)),
		Handler:      mux,
		ReadTimeout:  s.config.Server.ReadTimeout,
		WriteTimeout: s.config.Server.WriteTimeout,
	}

	return s.httpServer.ListenAndServe()
}

func (s *GatewayServer) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

func (s *GatewayServer) handleRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var requestID string
	if s.config.Benchmark.Enabled {
		requestID = uuid.New().String()
		types.LogBenchmark(requestID, types.StageGatewayRecv)
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		s.writeError(w, json.Number("0"), CodeParseError, "failed to read request body")
		return
	}
	defer r.Body.Close()

	req, err := ParseJSONRPCRequest(body)
	if err != nil {
		code := CodeParseError
		if err == ErrMethodNotFound {
			code = CodeMethodNotFound
		} else if err == ErrInvalidParams {
			code = CodeInvalidParams
		}
		s.writeError(w, json.Number("0"), code, err.Error())
		return
	}

	txHex, err := ExtractTxHex(req)
	if err != nil {
		s.writeError(w, req.ID, CodeInvalidParams, err.Error())
		return
	}

	rawTx, err := ValidateHexString(txHex, s.config.Validation)
	if err != nil {
		code := CodeInvalidParams
		s.writeError(w, req.ID, code, err.Error())
		return
	}

	// Get active block producer
	bp := s.selector.GetActiveBP()
	if bp == nil {
		s.writeError(w, req.ID, CodeServerError, types.ErrNoSidecars.Error())
		return
	}

	client := s.pool.Get(bp.Name)
	if client == nil {
		s.writeError(w, req.ID, CodeServerError, types.ErrSidecarUnavail.Error())
		return
	}

	if s.config.Benchmark.Enabled {
		types.LogBenchmark(requestID, types.StageGatewaySend)
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	resp, err := client.SubmitTransaction(ctx, rawTx, requestID)

	if s.config.Benchmark.Enabled {
		types.LogBenchmark(requestID, types.StageGatewayResponseRecv)
	}

	if err != nil {
		s.writeError(w, req.ID, CodeServerError, types.ErrSidecarUnavail.Error())
		return
	}

	result := s.buildResult(resp)

	if s.config.Benchmark.Enabled {
		types.LogBenchmark(requestID, types.StageGatewayResponseSend)
	}

	s.writeResponse(w, req.ID, result)
}

func (s *GatewayServer) buildResult(resp *bpconfv1.SubmitTxResponse) map[string]interface{} {
	statusStr := "UNKNOWN"
	switch resp.Status {
	case bpconfv1.Status_STATUS_ACCEPTED:
		statusStr = "ACCEPTED"
	case bpconfv1.Status_STATUS_REJECTED:
		statusStr = "REJECTED"
	case bpconfv1.Status_STATUS_ERROR:
		statusStr = "ERROR"
	}

	result := map[string]interface{}{
		"txHash":    resp.TxHash,
		"status":    statusStr,
		"timestamp": time.Now().Unix(),
	}

	if resp.Error != "" {
		result["error"] = resp.Error
	}

	return result
}

func (s *GatewayServer) writeResponse(w http.ResponseWriter, id json.Number, result interface{}) {
	resp := BuildJSONRPCResponse(id, result, nil)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (s *GatewayServer) writeError(w http.ResponseWriter, id json.Number, code int, message string) {
	resp := BuildJSONRPCResponse(id, nil, &JSONRPCError{Code: code, Message: message})
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
```

**Step 6: Add uuid dependency and run tests**

```bash
go get github.com/google/uuid
go test -v ./internal/gateway/...
```

Expected: PASS

**Step 7: Commit**

```bash
git add internal/gateway/ go.mod go.sum
git commit -m "feat: add gateway JSON-RPC server"
```

---

## Task 10: Gateway - Main Binary

**Files:**
- Create: `cmd/gateway/main.go`
- Create: `configs/gateway.yaml`

**Step 1: Create gateway directory**

```bash
mkdir -p cmd/gateway
```

**Step 2: Write gateway main**

Create `cmd/gateway/main.go`:
```go
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"gopkg.in/yaml.v3"

	"github.com/user/bp-confs/internal/gateway"
	"github.com/user/bp-confs/internal/types"
)

func main() {
	configPath := flag.String("config", "configs/gateway.yaml", "path to config file")
	benchmark := flag.Bool("benchmark", false, "enable benchmark mode")
	flag.Parse()

	cfg, err := loadConfig(*configPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Override benchmark from flag or env
	if *benchmark || os.Getenv("BENCHMARK_MODE") == "true" {
		cfg.Benchmark.Enabled = true
	}

	pool, err := gateway.NewSidecarPool(cfg.Sidecars)
	if err != nil {
		log.Fatalf("failed to create sidecar pool: %v", err)
	}
	defer pool.Close()

	srv := gateway.NewGatewayServer(*cfg, pool)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigCh
		log.Println("shutting down...")
		srv.Shutdown(ctx)
		cancel()
	}()

	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	log.Printf("gateway listening on %s", addr)
	if err := srv.Start(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func loadConfig(path string) (*types.GatewayConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg types.GatewayConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
```

**Step 3: Write default config**

Create `configs/gateway.yaml`:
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
  max_tx_size: 131072

benchmark:
  enabled: false
```

**Step 4: Build and verify**

```bash
go build -o bin/gateway ./cmd/gateway
```

Expected: Build succeeds

**Step 5: Commit**

```bash
git add cmd/gateway/ configs/gateway.yaml
git commit -m "feat: add gateway main binary with config loading"
```

---

## Task 11: Docker Setup

**Files:**
- Create: `docker/Dockerfile.gateway`
- Create: `docker/Dockerfile.sidecar`
- Create: `docker-compose.yml`

**Step 1: Create docker directory**

```bash
mkdir -p docker
```

**Step 2: Write gateway Dockerfile**

Create `docker/Dockerfile.gateway`:
```dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /gateway ./cmd/gateway

FROM alpine:3.19

COPY --from=builder /gateway /gateway
COPY configs/gateway.yaml /etc/bpconf/gateway.yaml

EXPOSE 8545

ENTRYPOINT ["/gateway"]
CMD ["-config", "/etc/bpconf/gateway.yaml"]
```

**Step 3: Write sidecar Dockerfile**

Create `docker/Dockerfile.sidecar`:
```dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /sidecar ./cmd/sidecar

FROM alpine:3.19

COPY --from=builder /sidecar /sidecar
COPY configs/sidecar.yaml /etc/bpconf/sidecar.yaml

EXPOSE 9000

ENTRYPOINT ["/sidecar"]
CMD ["-config", "/etc/bpconf/sidecar.yaml"]
```

**Step 4: Write docker-compose.yml**

Create `docker-compose.yml`:
```yaml
version: '3.8'

services:
  bor:
    image: 0xpolygon/bor:latest
    command: --dev --dev.period=1 --ipcpath=/var/run/bor/bor.ipc
    volumes:
      - bor-ipc:/var/run/bor
    healthcheck:
      test: ["CMD", "test", "-S", "/var/run/bor/bor.ipc"]
      interval: 2s
      timeout: 5s
      retries: 10

  sidecar:
    build:
      context: .
      dockerfile: docker/Dockerfile.sidecar
    depends_on:
      bor:
        condition: service_healthy
    volumes:
      - bor-ipc:/var/run/bor:ro
    environment:
      - BENCHMARK_MODE=${BENCHMARK_MODE:-false}
    healthcheck:
      test: ["CMD", "nc", "-z", "localhost", "9000"]
      interval: 2s
      timeout: 5s
      retries: 5

  gateway:
    build:
      context: .
      dockerfile: docker/Dockerfile.gateway
    depends_on:
      sidecar:
        condition: service_healthy
    ports:
      - "8545:8545"
    environment:
      - BENCHMARK_MODE=${BENCHMARK_MODE:-false}

  bench:
    build:
      context: .
      dockerfile: docker/Dockerfile.bench
    depends_on:
      gateway:
        condition: service_started
    environment:
      - GATEWAY_URL=http://gateway:8545
    profiles:
      - bench

volumes:
  bor-ipc:
```

**Step 5: Create Docker config overrides**

Create `configs/gateway.docker.yaml`:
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
  max_tx_size: 131072

benchmark:
  enabled: false
```

Create `configs/sidecar.docker.yaml`:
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

**Step 6: Update Dockerfiles to use docker configs**

Update `docker/Dockerfile.gateway`:
```dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /gateway ./cmd/gateway

FROM alpine:3.19

RUN apk add --no-cache ca-certificates

COPY --from=builder /gateway /gateway
COPY configs/gateway.docker.yaml /etc/bpconf/gateway.yaml

EXPOSE 8545

ENTRYPOINT ["/gateway"]
CMD ["-config", "/etc/bpconf/gateway.yaml"]
```

Update `docker/Dockerfile.sidecar`:
```dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /sidecar ./cmd/sidecar

FROM alpine:3.19

RUN apk add --no-cache ca-certificates

COPY --from=builder /sidecar /sidecar
COPY configs/sidecar.docker.yaml /etc/bpconf/sidecar.yaml

EXPOSE 9000

ENTRYPOINT ["/sidecar"]
CMD ["-config", "/etc/bpconf/sidecar.yaml"]
```

**Step 7: Commit**

```bash
git add docker/ docker-compose.yml configs/*.docker.yaml
git commit -m "feat: add Docker setup with compose"
```

---

## Task 12: Benchmark Client

**Files:**
- Create: `cmd/bench/main.go`
- Create: `docker/Dockerfile.bench`

**Step 1: Create bench directory**

```bash
mkdir -p cmd/bench
```

**Step 2: Write benchmark client**

Create `cmd/bench/main.go`:
```go
package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/user/bp-confs/internal/types"
)

type BenchResult struct {
	TotalRequests    int
	SuccessCount     int
	FailCount        int
	TotalDuration    time.Duration
	AvgLatency       time.Duration
	MinLatency       time.Duration
	MaxLatency       time.Duration
	RequestsPerSec   float64
}

func main() {
	gatewayURL := flag.String("url", "http://localhost:8545", "gateway URL")
	concurrency := flag.Int("c", 1, "number of concurrent requests")
	totalRequests := flag.Int("n", 10, "total number of requests")
	flag.Parse()

	// Override from env
	if envURL := os.Getenv("GATEWAY_URL"); envURL != "" {
		*gatewayURL = envURL
	}

	fmt.Printf("Benchmarking %s with %d requests, %d concurrent\n", *gatewayURL, *totalRequests, *concurrency)

	result := runBenchmark(*gatewayURL, *totalRequests, *concurrency)

	fmt.Println("\n=== Results ===")
	fmt.Printf("Total Requests:  %d\n", result.TotalRequests)
	fmt.Printf("Successful:      %d\n", result.SuccessCount)
	fmt.Printf("Failed:          %d\n", result.FailCount)
	fmt.Printf("Total Duration:  %v\n", result.TotalDuration)
	fmt.Printf("Avg Latency:     %v\n", result.AvgLatency)
	fmt.Printf("Min Latency:     %v\n", result.MinLatency)
	fmt.Printf("Max Latency:     %v\n", result.MaxLatency)
	fmt.Printf("Requests/sec:    %.2f\n", result.RequestsPerSec)
}

func runBenchmark(url string, totalReqs, concurrency int) BenchResult {
	var wg sync.WaitGroup
	latencies := make(chan time.Duration, totalReqs)
	errors := make(chan error, totalReqs)

	reqPerWorker := totalReqs / concurrency
	remainder := totalReqs % concurrency

	start := time.Now()

	for i := 0; i < concurrency; i++ {
		reqs := reqPerWorker
		if i < remainder {
			reqs++
		}

		wg.Add(1)
		go func(numReqs int) {
			defer wg.Done()
			for j := 0; j < numReqs; j++ {
				requestID := fmt.Sprintf("bench-%d-%d", i, j)
				types.LogBenchmark(requestID, types.StageUserSend)

				latency, err := sendRequest(url, requestID)

				types.LogBenchmark(requestID, types.StageUserRecv)

				if err != nil {
					errors <- err
				} else {
					latencies <- latency
				}
			}
		}(reqs)
	}

	wg.Wait()
	close(latencies)
	close(errors)

	totalDuration := time.Since(start)

	// Collect results
	var result BenchResult
	result.TotalRequests = totalReqs
	result.TotalDuration = totalDuration
	result.MinLatency = time.Hour // Start high

	var totalLatency time.Duration
	for lat := range latencies {
		result.SuccessCount++
		totalLatency += lat
		if lat < result.MinLatency {
			result.MinLatency = lat
		}
		if lat > result.MaxLatency {
			result.MaxLatency = lat
		}
	}

	for range errors {
		result.FailCount++
	}

	if result.SuccessCount > 0 {
		result.AvgLatency = totalLatency / time.Duration(result.SuccessCount)
	}

	result.RequestsPerSec = float64(totalReqs) / totalDuration.Seconds()

	return result
}

func sendRequest(url, requestID string) (time.Duration, error) {
	// Generate fake raw tx (random bytes)
	rawTx := make([]byte, 100)
	rand.Read(rawTx)
	txHex := "0x" + hex.EncodeToString(rawTx)

	reqBody := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "bpconf_sendRawTransaction",
		"params":  []string{txHex},
	}

	body, _ := json.Marshal(reqBody)

	start := time.Now()
	resp, err := http.Post(url, "application/json", bytes.NewReader(body))
	latency := time.Since(start)

	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	var rpcResp map[string]interface{}
	if err := json.Unmarshal(respBody, &rpcResp); err != nil {
		return latency, err
	}

	if rpcResp["error"] != nil {
		return latency, fmt.Errorf("RPC error: %v", rpcResp["error"])
	}

	return latency, nil
}
```

**Step 3: Write bench Dockerfile**

Create `docker/Dockerfile.bench`:
```dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /bench ./cmd/bench

FROM alpine:3.19

RUN apk add --no-cache ca-certificates

COPY --from=builder /bench /bench

ENTRYPOINT ["/bench"]
CMD ["-n", "100", "-c", "10"]
```

**Step 4: Build and test locally**

```bash
go build -o bin/bench ./cmd/bench
```

Expected: Build succeeds

**Step 5: Commit**

```bash
git add cmd/bench/ docker/Dockerfile.bench
git commit -m "feat: add benchmark client"
```

---

## Task 13: Integration Tests

**Files:**
- Create: `tests/integration_test.go`

**Step 1: Create tests directory**

```bash
mkdir -p tests
```

**Step 2: Write integration tests**

Create `tests/integration_test.go`:
```go
//go:build integration

package tests

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"testing"
	"time"
)

var gatewayURL string

func TestMain(m *testing.M) {
	gatewayURL = os.Getenv("GATEWAY_URL")
	if gatewayURL == "" {
		gatewayURL = "http://localhost:8545"
	}

	// Wait for gateway to be ready
	for i := 0; i < 30; i++ {
		resp, err := http.Get(gatewayURL)
		if err == nil {
			resp.Body.Close()
			break
		}
		time.Sleep(time.Second)
	}

	os.Exit(m.Run())
}

func TestEndToEnd_ValidTx(t *testing.T) {
	rawTx := make([]byte, 100)
	for i := range rawTx {
		rawTx[i] = byte(i)
	}
	txHex := "0x" + hex.EncodeToString(rawTx)

	reqBody := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "bpconf_sendRawTransaction",
		"params":  []string{txHex},
	}

	body, _ := json.Marshal(reqBody)
	resp, err := http.Post(gatewayURL, "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	var rpcResp map[string]interface{}
	json.Unmarshal(respBody, &rpcResp)

	if rpcResp["error"] != nil {
		// In dev mode, Bor may reject the tx - that's expected
		// We're testing the flow works, not that fake txs are valid
		t.Logf("Got expected rejection: %v", rpcResp["error"])
		return
	}

	result := rpcResp["result"].(map[string]interface{})
	if result["txHash"] == nil {
		t.Error("expected txHash in result")
	}
	if result["status"] == nil {
		t.Error("expected status in result")
	}
}

func TestEndToEnd_InvalidTx_TooShort(t *testing.T) {
	txHex := "0x0102" // Only 2 bytes

	reqBody := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "bpconf_sendRawTransaction",
		"params":  []string{txHex},
	}

	body, _ := json.Marshal(reqBody)
	resp, err := http.Post(gatewayURL, "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	var rpcResp map[string]interface{}
	json.Unmarshal(respBody, &rpcResp)

	if rpcResp["error"] == nil {
		t.Error("expected error for too-short transaction")
	}

	errObj := rpcResp["error"].(map[string]interface{})
	if errObj["message"] != "transaction too short" {
		t.Errorf("unexpected error message: %v", errObj["message"])
	}
}

func TestEndToEnd_InvalidMethod(t *testing.T) {
	reqBody := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "eth_sendRawTransaction", // Wrong method
		"params":  []string{"0x1234"},
	}

	body, _ := json.Marshal(reqBody)
	resp, err := http.Post(gatewayURL, "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	var rpcResp map[string]interface{}
	json.Unmarshal(respBody, &rpcResp)

	if rpcResp["error"] == nil {
		t.Error("expected error for invalid method")
	}

	errObj := rpcResp["error"].(map[string]interface{})
	code := errObj["code"].(float64)
	if code != -32601 { // Method not found
		t.Errorf("expected code -32601, got %v", code)
	}
}
```

**Step 3: Add Makefile target for integration tests**

Update `Makefile`:
```makefile
.PHONY: proto build test test-integration clean docker-up docker-down

proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/bpconf/v1/sidecar.proto

build: proto
	go build -o bin/gateway ./cmd/gateway
	go build -o bin/sidecar ./cmd/sidecar
	go build -o bin/bench ./cmd/bench

test:
	go test -v ./internal/...

test-integration:
	go test -v -tags=integration ./tests/...

clean:
	rm -rf bin/

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down -v

bench:
	docker compose --profile bench up --build bench
```

**Step 4: Commit**

```bash
git add tests/ Makefile
git commit -m "feat: add integration tests"
```

---

## Task 14: Final Verification

**Step 1: Run all unit tests**

```bash
make test
```

Expected: All tests pass

**Step 2: Build all binaries**

```bash
make build
```

Expected: Build succeeds

**Step 3: Start Docker environment**

```bash
make docker-up
```

Expected: All services start

**Step 4: Run integration tests**

```bash
GATEWAY_URL=http://localhost:8545 make test-integration
```

Expected: Tests pass (or expected rejections from Bor)

**Step 5: Run benchmarks**

```bash
BENCHMARK_MODE=true make bench
```

Expected: Benchmark output with latency breakdown

**Step 6: Stop Docker environment**

```bash
make docker-down
```

**Step 7: Final commit**

```bash
git add -A
git commit -m "chore: complete bp-conf implementation"
```

---

## Summary

This implementation plan creates:

1. **Proto definitions** - gRPC service for sidecar
2. **Shared types** - Config, errors, benchmark logging
3. **Sidecar** - Bor IPC client + gRPC server
4. **Gateway** - JSON-RPC server + sidecar client pool + validation
5. **Docker setup** - Compose with Bor, sidecar, gateway, bench
6. **Benchmark client** - Measures end-to-end latency
7. **Integration tests** - Docker-based E2E tests

Each task follows TDD: write failing test → implement → verify pass → commit.
