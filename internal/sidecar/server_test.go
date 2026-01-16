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
