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
