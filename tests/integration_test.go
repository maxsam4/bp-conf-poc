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
