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
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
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
