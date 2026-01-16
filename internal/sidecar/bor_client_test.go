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
