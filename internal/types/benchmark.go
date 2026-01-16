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
