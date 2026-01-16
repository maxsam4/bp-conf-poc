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
