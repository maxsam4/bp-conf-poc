package gateway

import (
	"context"
	"encoding/json"
	"fmt"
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

	addr := fmt.Sprintf("%s:%d", s.config.Server.Host, s.config.Server.Port)
	s.httpServer = &http.Server{
		Addr:         addr,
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
		s.writeError(w, req.ID, CodeInvalidParams, err.Error())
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
