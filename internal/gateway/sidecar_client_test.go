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
